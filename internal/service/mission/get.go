package mission

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) GetList(ctx context.Context) ([]models.Mission, error) {
	return s.repo.GetList(ctx)
}

func (s *srv) Get(ctx context.Context, id int64) (models.Mission, error) {
	return s.repo.Get(ctx, id)
}
