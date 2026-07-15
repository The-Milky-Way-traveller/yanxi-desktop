package session

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"yanxipro/source/modules/db"
)

// Session represents a chat session.
type Session struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// Service is the session CRUD interface.
type Service interface {
	Create(ctx context.Context, name string) (*Session, error)
	Get(ctx context.Context, id string) (*Session, error)
	List(ctx context.Context) ([]*Session, error)
	Update(ctx context.Context, id, name string) error
	Delete(ctx context.Context, id string) error
}

type service struct {
	db *db.DB
}

// NewService creates a session service.
func NewService(database *db.DB) Service {
	return &service{db: database}
}

func (s *service) Create(ctx context.Context, name string) (*Session, error) {
	id := uuid.New().String()
	if name == "" {
		name = fmt.Sprintf("Chat %s", time.Now().Format("2006-01-02 15:04"))
	}
	if err := s.db.Query().CreateSession(ctx, id, name); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return s.Get(ctx, id)
}

func (s *service) Get(ctx context.Context, id string) (*Session, error) {
	raw, err := s.db.Query().GetSession(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Session{
		ID:        raw.ID,
		Name:      raw.Name,
		CreatedAt: raw.CreatedAt,
		UpdatedAt: raw.UpdatedAt,
	}, nil
}

func (s *service) List(ctx context.Context) ([]*Session, error) {
	raw, err := s.db.Query().ListSessions(ctx)
	if err != nil {
		return nil, err
	}
	sessions := make([]*Session, len(raw))
	for i, r := range raw {
		sessions[i] = &Session{
			ID:        r.ID,
			Name:      r.Name,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return sessions, nil
}

func (s *service) Update(ctx context.Context, id, name string) error {
	return s.db.Query().UpdateSession(ctx, id, name)
}

func (s *service) Delete(ctx context.Context, id string) error {
	return s.db.Query().DeleteSession(ctx, id)
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "session module loaded"}
}
