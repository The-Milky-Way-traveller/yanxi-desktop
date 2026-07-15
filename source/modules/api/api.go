package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"yanxipro/source/modules/agent"
	"yanxipro/source/modules/config"
	"yanxipro/source/modules/db"
	"yanxipro/source/modules/history"
	"yanxipro/source/modules/mcpclient"
	"yanxipro/source/modules/message"
	"yanxipro/source/modules/permission"
	"yanxipro/source/modules/pubsub"
	"yanxipro/source/modules/session"
)

// Server is the HTTP API server.
type Server struct {
	port       int
	cfg        *config.Config
	db         *db.DB
	messages   message.Service
	sessions   session.Service
	history    history.Service
	permission permission.Service
	bus        *pubsub.Broker[permission.PermissionRequest]
	mcp        *mcpclient.MCPClient
	agent      agent.Service
}

// NewServer creates an API server with all dependencies.
func NewServer(port int, cfg *config.Config, database *db.DB,
	msgSvc message.Service, sessSvc session.Service,
	histSvc history.Service, permSvc permission.Service,
	bus *pubsub.Broker[permission.PermissionRequest],
	mcpCli *mcpclient.MCPClient, a agent.Service) *Server {
	return &Server{
		port:       port,
		cfg:        cfg,
		db:         database,
		messages:   msgSvc,
		sessions:   sessSvc,
		history:    histSvc,
		permission: permSvc,
		bus:        bus,
		mcp:        mcpCli,
		agent:      a,
	}
}

// Start begins listening on the configured port.
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/health", s.handleHealth)

	// Chat (matching SendMessage in app.go)
	mux.HandleFunc("POST /api/chat", s.handleChat)
	mux.HandleFunc("POST /api/chat/stream", s.handleChatStream)
	mux.HandleFunc("POST /api/abort", s.handleAbort)
	mux.HandleFunc("GET /api/busy", s.handleIsBusy)

	// Sessions
	mux.HandleFunc("GET /api/sessions", s.handleListSessions)
	mux.HandleFunc("POST /api/sessions", s.handleCreateSession)
	mux.HandleFunc("GET /api/sessions/{id}", s.handleGetSession)
	mux.HandleFunc("DELETE /api/sessions/{id}", s.handleDeleteSession)
	mux.HandleFunc("PUT /api/sessions/{id}", s.handleUpdateSession)

	// Messages
	mux.HandleFunc("GET /api/sessions/{id}/messages", s.handleGetMessages)

	// Config (matching GetConfig/SaveAPIKey/SaveModelPreset in app.go)
	mux.HandleFunc("GET /api/config", s.handleGetConfig)
	mux.HandleFunc("POST /api/config/apikey", s.handleSaveAPIKey)
	mux.HandleFunc("POST /api/config/model", s.handleSaveModelPreset)

	// MCP (matching CallMCPTool in app.go)
	mux.HandleFunc("GET /api/mcp/tools", s.handleListMCPTools)
	mux.HandleFunc("POST /api/mcp/call", s.handleCallMCPTool)

	// Module discovery (wraps yanxi-single MCP)
	mux.HandleFunc("POST /api/module/discover", s.handleModuleDiscover)

	// Project info (matching GetProjectDir/GetBinaryInfo in app.go)
	mux.HandleFunc("GET /api/project", s.handleGetProjectInfo)

	// Permission events (SSE)
	mux.HandleFunc("GET /api/permission/events", s.handlePermissionEvents)
	mux.HandleFunc("POST /api/permission/grant", s.handlePermissionGrant)
	mux.HandleFunc("POST /api/permission/deny", s.handlePermissionDeny)
	mux.HandleFunc("POST /api/permission/auto-approve", s.handleAutoApprove)

	addr := fmt.Sprintf("127.0.0.1:%d", s.port)
	log.Printf("API server listening on %s", addr)
	return http.ListenAndServe(addr, corsMiddleware(mux))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// --- Health ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{
		"status":  "ok",
		"version": "0.1.0",
	})
}

// --- Chat (matching SendMessage in app.go) ---

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message   string `json:"message"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.SessionID == "" {
		writeError(w, http.StatusBadRequest, "session_id required")
		return
	}

	// Create user message
	userMsg, err := s.messages.Create(r.Context(), req.SessionID, "user", req.Message)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Run agent (non-blocking, agent pushes results via events)
	eventCh, err := s.agent.Run(r.Context(), req.SessionID, req.Message)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Wait for first response event
	timeout := time.After(60 * time.Second)
	var reply string
	select {
	case event := <-eventCh:
		if event.Error != nil {
			writeError(w, http.StatusInternalServerError, event.Error.Error())
			return
		}
		reply = event.Message.Content
	case <-timeout:
		writeError(w, http.StatusGatewayTimeout, "agent timeout")
		return
	}

	writeJSON(w, map[string]interface{}{
		"reply":      reply,
		"session_id": req.SessionID,
		"user_msg":   userMsg,
	})
}

// handleChatStream provides SSE streaming for agent responses.
func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message   string `json:"message"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Create user message
	s.messages.Create(r.Context(), req.SessionID, "user", req.Message)

	// Subscribe to events from the agent
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	sub := s.agent.Subscribe(ctx)

	eventCh, err := s.agent.Run(ctx, req.SessionID, req.Message)
	if err != nil {
		fmt.Fprintf(w, "data: %s\n\n", mustJSON(map[string]interface{}{"error": err.Error()}))
		flusher.Flush()
		return
	}

	for {
		select {
		case event, ok := <-eventCh:
			if !ok {
				fmt.Fprintf(w, "data: %s\n\n", mustJSON(map[string]interface{}{"type": "done"}))
				flusher.Flush()
				return
			}
			if event.Error != nil {
				fmt.Fprintf(w, "data: %s\n\n", mustJSON(map[string]interface{}{"type": "error", "error": event.Error.Error()}))
				flusher.Flush()
				return
			}
			data := mustJSON(map[string]interface{}{
				"type":    "response",
				"role":    event.Message.Role,
				"content": event.Message.Content,
			})
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()

		case ae := <-sub:
			data := mustJSON(map[string]interface{}{
				"type":          "agent_event",
				"event_type":    ae.Type,
				"session_id":    ae.Payload.SessionID,
				"progress":      ae.Payload.Progress,
			})
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()

		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) handleAbort(w http.ResponseWriter, r *http.Request) {
	s.agent.Cancel("all")
	writeJSON(w, map[string]string{"status": "cancelled"})
}

func (s *Server) handleIsBusy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]bool{"busy": s.agent.IsBusy()})
}

// --- Sessions ---

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	ss, err := s.sessions.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]interface{}{"sessions": ss})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	sess, err := s.sessions.Create(r.Context(), req.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]interface{}{"session": sess})
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := s.sessions.Get(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	msgs, _ := s.messages.GetBySession(r.Context(), id)
	writeJSON(w, map[string]interface{}{"session": sess, "messages": msgs})
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.sessions.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "deleted"})
}

func (s *Server) handleUpdateSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if err := s.sessions.Update(r.Context(), id, req.Name); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "updated"})
}

func (s *Server) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	msgs, err := s.messages.GetBySession(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]interface{}{"messages": msgs})
}

// --- Config ---

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{"config": s.cfg.All()})
}

func (s *Server) handleSaveAPIKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string `json:"provider"`
		Key      string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	s.cfg.SetAPIKey(req.Provider, req.Key)
	writeJSON(w, map[string]string{"status": "saved"})
}

func (s *Server) handleSaveModelPreset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Preset string `json:"preset"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	config.UpdateAgentModel(config.AgentCoder, req.Preset)
	writeJSON(w, map[string]string{"status": "saved"})
}

// --- MCP ---

func (s *Server) handleListMCPTools(w http.ResponseWriter, r *http.Request) {
	tools, err := s.mcp.ListTools(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]interface{}{"tools": tools})
}

func (s *Server) handleCallMCPTool(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tool string                 `json:"tool"`
		Args map[string]interface{} `json:"args"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	result, err := s.mcp.CallTool(r.Context(), req.Tool, req.Args)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var parsed interface{}
	json.Unmarshal(result, &parsed)
	writeJSON(w, parsed)
}

// --- Module ---

func (s *Server) handleModuleDiscover(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectDir string `json:"project_dir"`
		Lazy       bool   `json:"lazy"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	result, err := s.mcp.CallTool(r.Context(), "module_discover", map[string]interface{}{
		"project_dir": req.ProjectDir,
		"lazy":        req.Lazy,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var parsed interface{}
	json.Unmarshal(result, &parsed)
	writeJSON(w, parsed)
}

// --- Project Info ---

func (s *Server) handleGetProjectInfo(w http.ResponseWriter, r *http.Request) {
	var mcpStatus string
	if s.mcp != nil {
		mcpStatus = "connected"
	} else {
		mcpStatus = "disconnected"
	}
	writeJSON(w, map[string]interface{}{
		"project_dir": config.WorkingDirectory(),
		"mcp_status":  mcpStatus,
	})
}

// --- Permission SSE ---

func (s *Server) handlePermissionEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	sub := s.bus.Subscribe(ctx)
	for {
		select {
		case event, ok := <-sub:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", mustJSON(map[string]interface{}{
				"type":    "permission_request",
				"payload": event.Payload,
			}))
			flusher.Flush()
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) handlePermissionGrant(w http.ResponseWriter, r *http.Request) {
	var req permission.PermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	s.permission.Grant(req)
	writeJSON(w, map[string]string{"status": "granted"})
}

func (s *Server) handlePermissionDeny(w http.ResponseWriter, r *http.Request) {
	var req permission.PermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	s.permission.Deny(req)
	writeJSON(w, map[string]string{"status": "denied"})
}

func (s *Server) handleAutoApprove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID string `json:"session_id"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	s.permission.AutoApproveSession(req.SessionID)
	writeJSON(w, map[string]string{"status": "ok"})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func mustJSON(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "api module loaded"}
}
