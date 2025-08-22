package missionrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) MissionComplete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Model(models.Mission{}).
		Updates(map[string]any{"completed": true}).Error
}

func (r *repo) TargetComplete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Model(models.Target{}).
		Updates(map[string]any{"completed": true}).Error
}
