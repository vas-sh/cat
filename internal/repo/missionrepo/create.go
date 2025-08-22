package missionrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) Create(ctx context.Context, res *models.Mission) error {
	return r.db.WithContext(ctx).Create(res).Error
}
