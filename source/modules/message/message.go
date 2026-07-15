package message

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"yanxipro/source/modules/db"
)

// Message represents a chat message.
type Message struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at,omitempty"`
}

// Service is the message CRUD interface.
type Service interface {
	Create(ctx context.Context, sessionID, role, content string) (*Message, error)
	GetBySession(ctx context.Context, sessionID string) ([]*Message, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	db *db.DB
}

// NewService creates a message service.
func NewService(database *db.DB) Service {
	return &service{db: database}
}

func (s *service) Create(ctx context.Context, sessionID, role, content string) (*Message, error) {
	id := uuid.New().String()
	if err := s.db.Query().CreateMessage(ctx, id, sessionID, role, content); err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}
	return &Message{
		ID:        id,
		SessionID: sessionID,
		Role:      role,
		Content:   content,
	}, nil
}

func (s *service) GetBySession(ctx context.Context, sessionID string) ([]*Message, error) {
	raw, err := s.db.Query().ListMessagesBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	msgs := make([]*Message, len(raw))
	for i, r := range raw {
		msgs[i] = &Message{
			ID:        r.ID,
			SessionID: r.SessionID,
			Role:      r.Role,
			Content:   r.Content,
			CreatedAt: r.CreatedAt,
		}
	}
	return msgs, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	return s.db.Query().DeleteMessage(ctx, id)
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "message module loaded"}
}
