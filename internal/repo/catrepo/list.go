package catrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) List(ctx context.Context) (cats []models.Cat, err error) {
	err = r.db.WithContext(ctx).Find(&cats).Error
	return
}
