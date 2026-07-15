package history

import (
	"context"

	"github.com/google/uuid"
	"yanxipro/source/modules/db"
)

// Service tracks file edit history.
type Service interface {
	Record(ctx context.Context, sessionID, path, oldContent, newContent string) error
	GetBySession(ctx context.Context, sessionID string) ([]*db.File, error)
}

type service struct {
	database *db.DB
}

// NewService creates a history service.
func NewService(database *db.DB) Service {
	return &service{database: database}
}

func (s *service) Record(ctx context.Context, sessionID, path, oldContent, newContent string) error {
	id := uuid.New().String()
	return s.database.Query().CreateFile(ctx, id, sessionID, path, newContent, oldContent)
}

func (s *service) GetBySession(ctx context.Context, sessionID string) ([]*db.File, error) {
	raw, err := s.database.Query().ListFilesBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	files := make([]*db.File, len(raw))
	for i := range raw {
		files[i] = &raw[i]
	}
	return files, nil
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "history module loaded"}
}
