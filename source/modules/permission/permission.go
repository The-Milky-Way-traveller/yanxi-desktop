package permission

import (
	"errors"
	"path/filepath"
	"slices"
	"sync"

	"github.com/google/uuid"
	"yanxipro/source/modules/config"
	"yanxipro/source/modules/pubsub"
)

var ErrorPermissionDenied = errors.New("permission denied")

// CreatePermissionRequest is the input to request a permission.
type CreatePermissionRequest struct {
	SessionID   string      `json:"session_id"`
	ToolName    string      `json:"tool_name"`
	Description string      `json:"description"`
	Action      string      `json:"action"`
	Params      interface{} `json:"params"`
	Path        string      `json:"path"`
}

// PermissionRequest represents a pending permission decision.
type PermissionRequest struct {
	ID          string      `json:"id"`
	SessionID   string      `json:"session_id"`
	ToolName    string      `json:"tool_name"`
	Description string      `json:"description"`
	Action      string      `json:"action"`
	Params      interface{} `json:"params"`
	Path        string      `json:"path"`
}

// Service is the permission approval interface.
type Service interface {
	pubsub.Suscriber[PermissionRequest]
	GrantPersistant(permission PermissionRequest)
	Grant(permission PermissionRequest)
	Deny(permission PermissionRequest)
	Request(opts CreatePermissionRequest) bool
	AutoApproveSession(sessionID string)
}

type permissionService struct {
	*pubsub.Broker[PermissionRequest]

	sessionPermissions  []PermissionRequest
	pendingRequests     sync.Map
	autoApproveSessions []string
}

// NewPermissionService creates a new permission service.
func NewPermissionService() Service {
	return &permissionService{
		Broker:              pubsub.NewBroker[PermissionRequest](),
		sessionPermissions:  make([]PermissionRequest, 0),
		autoApproveSessions: make([]string, 0),
	}
}

func (s *permissionService) GrantPersistant(permission PermissionRequest) {
	respCh, ok := s.pendingRequests.Load(permission.ID)
	if ok {
		respCh.(chan bool) <- true
	}
	s.sessionPermissions = append(s.sessionPermissions, permission)
}

func (s *permissionService) Grant(permission PermissionRequest) {
	respCh, ok := s.pendingRequests.Load(permission.ID)
	if ok {
		respCh.(chan bool) <- true
	}
}

func (s *permissionService) Deny(permission PermissionRequest) {
	respCh, ok := s.pendingRequests.Load(permission.ID)
	if ok {
		respCh.(chan bool) <- false
	}
}

func (s *permissionService) Request(opts CreatePermissionRequest) bool {
	if slices.Contains(s.autoApproveSessions, opts.SessionID) {
		return true
	}
	dir := filepath.Dir(opts.Path)
	if dir == "." {
		dir = config.WorkingDirectory()
	}
	p := PermissionRequest{
		ID:          uuid.New().String(),
		Path:        dir,
		SessionID:   opts.SessionID,
		ToolName:    opts.ToolName,
		Description: opts.Description,
		Action:      opts.Action,
		Params:      opts.Params,
	}

	// Check if already granted persistently
	for _, granted := range s.sessionPermissions {
		if granted.ToolName == p.ToolName && granted.Action == p.Action &&
			granted.SessionID == p.SessionID && granted.Path == p.Path {
			return true
		}
	}

	respCh := make(chan bool, 1)
	s.pendingRequests.Store(p.ID, respCh)
	s.Publish(pubsub.EventCreated, p)

	select {
	case granted := <-respCh:
		return granted
	default:
		return false
	}
}

func (s *permissionService) AutoApproveSession(sessionID string) {
	if !slices.Contains(s.autoApproveSessions, sessionID) {
		s.autoApproveSessions = append(s.autoApproveSessions, sessionID)
	}
}

// GetBroker returns the underlying pubsub broker for SSE streaming.
func (s *permissionService) GetBroker() *pubsub.Broker[PermissionRequest] {
	return s.Broker
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "permission module loaded"}
}
