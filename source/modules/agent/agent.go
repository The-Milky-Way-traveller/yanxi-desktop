package agent

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"yanxipro/source/modules/config"
	"yanxipro/source/modules/message"
	"yanxipro/source/modules/models"
	"yanxipro/source/modules/permission"
	"yanxipro/source/modules/provider"
	"yanxipro/source/modules/pubsub"
	"yanxipro/source/modules/session"
	"yanxipro/source/modules/tools"
)

var (
	ErrRequestCancelled = errors.New("request cancelled by user")
	ErrSessionBusy      = errors.New("session is already processing a request")
)

type AgentEventType string

const (
	AgentEventTypeResponse  AgentEventType = "response"
	AgentEventTypeError     AgentEventType = "error"
	AgentEventTypeSummarize AgentEventType = "summarize"
)

type AgentEvent struct {
	Type      AgentEventType
	Message   message.Message
	Error     error
	SessionID string
	Progress  string
	Done      bool
}

type Service interface {
	pubsub.Suscriber[AgentEvent]
	Run(ctx context.Context, sessionID string, content string) (<-chan AgentEvent, error)
	Cancel(sessionID string)
	IsSessionBusy(sessionID string) bool
	IsBusy() bool
	Summarize(ctx context.Context, sessionID string) error
}

type agent struct {
	*pubsub.Broker[AgentEvent]
	sessions   session.Service
	messages   message.Service
	provider   provider.Provider
	model      models.Model
	toolSet    *tools.ToolSet
	permSvc    permission.Service
	activeRequests sync.Map
}

func NewAgent(
	ctx context.Context,
	sessSvc session.Service,
	msgSvc message.Service,
	ts *tools.ToolSet,
	permSvc permission.Service,
) (Service, error) {
	cfg := config.Get()
	agentConfig := cfg.Agents[config.AgentCoder]

	modelID := models.ModelID(agentConfig.Model)
	model, ok := models.GetModel(modelID)
	if !ok {
		model = models.AnthropicModels[models.Claude37Sonnet]
	}

	apiKey := ""
	if p, ok := cfg.Providers[string(model.Provider)]; ok {
		apiKey = p.APIKey
	}

	p := provider.NewProvider(model.Provider, apiKey)

	return &agent{
		Broker:    pubsub.NewBroker[AgentEvent](),
		sessions:  sessSvc,
		messages:  msgSvc,
		provider:  p,
		model:     model,
		toolSet:   ts,
		permSvc:   permSvc,
	}, nil
}

func (a *agent) Run(ctx context.Context, sessionID string, content string) (<-chan AgentEvent, error) {
	if _, loaded := a.activeRequests.LoadOrStore(sessionID, true); loaded {
		return nil, ErrSessionBusy
	}

	eventCh := make(chan AgentEvent, 64)

	go func() {
		defer func() {
			a.activeRequests.Delete(sessionID)
			close(eventCh)
		}()

		a.messages.Create(ctx, sessionID, "user", content)
		history, _ := a.messages.GetBySession(ctx, sessionID)
		msgs := a.convertHistory(history)

		systemPrompt := "You are yanxipro, an AI coding assistant. You can use tools to help. " +
			"Be concise. When you use a tool, describe what you did."

		toolDefs := a.toolDefs()

		for i := 0; i < 15; i++ {
			select {
			case <-ctx.Done():
				eventCh <- AgentEvent{Type: AgentEventTypeError, Error: ErrRequestCancelled}
				return
			default:
			}

			eventStream, err := a.provider.StreamChat(ctx, a.model, systemPrompt, msgs, toolDefs)
			if err != nil {
				eventCh <- AgentEvent{Type: AgentEventTypeError, Error: fmt.Errorf("LLM: %w", err)}
				return
			}

			var sb stringsBuilder

			for evt := range eventStream {
				switch evt.Type {
				case provider.EventTypeChunk:
					sb.Write(evt.Content)
					eventCh <- AgentEvent{Type: AgentEventTypeResponse, SessionID: sessionID, Progress: evt.Content}

				case provider.EventTypeToolUse:
					tu := evt.ToolUse
					// Store assistant's text response so far
					if sb.String() != "" {
						msgs = append(msgs, provider.Message{Role: "assistant", Content: sb.String()})
						sb.Reset()
					}
					// Execute the real tool
					result := a.execTool(ctx, tu)
					msgs = append(msgs, provider.Message{
						Role: "tool", ToolUseID: tu.ID, ToolName: tu.Name, ToolResult: result,
					})

				case provider.EventTypeDone:
					finalText := sb.String()
					if finalText != "" {
						if am, _ := a.messages.Create(ctx, sessionID, "assistant", finalText); am != nil {
							eventCh <- AgentEvent{Type: AgentEventTypeResponse, Message: *am}
						}
					}
					a.autoTitle(ctx, sessionID, content)
					return

				case provider.EventTypeError:
					eventCh <- AgentEvent{Type: AgentEventTypeError, Error: evt.Error}
					return
				}
			}
		}
	}()

	return eventCh, nil
}

func (a *agent) execTool(ctx context.Context, tu *provider.ToolUse) string {
	t, ok := a.toolSet.Get(tu.Name)
	if !ok {
		return fmt.Sprintf("Error: unknown tool %q", tu.Name)
	}
	// Auto-approve the session
	a.permSvc.AutoApproveSession("")
	result, err := t.Run(ctx, tu.Input)
	if err != nil {
		return fmt.Sprintf("Tool error: %v", err)
	}
	return fmt.Sprintf("%v", result)
}

func (a *agent) toolDefs() []provider.ToolDefinition {
	var defs []provider.ToolDefinition
	for _, t := range a.toolSet.List() {
		defs = append(defs, provider.ToolDefinition{
			Name: t.Name, Description: t.Description, InputSchema: t.Parameters,
		})
	}
	return defs
}

func (a *agent) convertHistory(msgs []*message.Message) []provider.Message {
	var r []provider.Message
	for _, m := range msgs {
		r = append(r, provider.Message{Role: m.Role, Content: m.Content})
	}
	return r
}

func (a *agent) autoTitle(ctx context.Context, sessionID, content string) {
	s, _ := a.sessions.Get(ctx, sessionID)
	if s != nil && (s.Name == "" || len(s.Name) < 3) {
		t := content
		if len(t) > 50 {
			t = t[:50]
		}
		a.sessions.Update(ctx, sessionID, t)
	}
}

func (a *agent) Cancel(sessionID string) {
	if sessionID == "all" {
		a.activeRequests.Range(func(k, v interface{}) bool { a.activeRequests.Delete(k); return true })
		return
	}
	a.activeRequests.Delete(sessionID)
}

func (a *agent) IsSessionBusy(sessionID string) bool {
	_, loaded := a.activeRequests.Load(sessionID)
	return loaded
}

func (a *agent) IsBusy() bool {
	busy := false
	a.activeRequests.Range(func(_, _ interface{}) bool { busy = true; return false })
	return busy
}

func (a *agent) Summarize(ctx context.Context, sessionID string) error { return nil }

type stringsBuilder struct{ data []byte }
func (s *stringsBuilder) Write(t string) { s.data = append(s.data, []byte(t)...) }
func (s *stringsBuilder) String() string { return string(s.data) }
func (s *stringsBuilder) Reset()         { s.data = s.data[:0] }

var Handler = handler
func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "agent module loaded"}
}
