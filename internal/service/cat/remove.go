package cat

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) Remove(ctx context.Context, id int64) error {
	if id <= 0 {
		return models.ErrValueEmpty
	}
	return s.repo.Remove(ctx, id)
}
