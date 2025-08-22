package catrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) Remove(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(models.Cat{}, "id = ?", id).Error
}
