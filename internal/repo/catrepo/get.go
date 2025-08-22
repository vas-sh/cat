package catrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) Get(ctx context.Context, id int64) (cat models.Cat, err error) {
	err = r.db.WithContext(ctx).Where("id = ?", id).First(&cat).Error
	return
}
