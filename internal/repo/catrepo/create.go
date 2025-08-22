package catrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) Create(ctx context.Context, res *models.Cat) error {
	err := r.db.WithContext(ctx).Create(res).Error
	return err
}
