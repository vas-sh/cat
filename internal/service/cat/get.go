package cat

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) Get(ctx context.Context, id int64) (models.Cat, error) {
	return s.repo.Get(ctx, id)
}
