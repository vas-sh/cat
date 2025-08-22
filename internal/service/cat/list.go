package cat

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) List(ctx context.Context) ([]models.Cat, error) {
	return s.repo.List(ctx)
}
