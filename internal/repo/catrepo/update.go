package catrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) Update(ctx context.Context, salary float32, id int64) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Model(models.Cat{}).
		Updates(map[string]any{"salary": salary}).Error
}
