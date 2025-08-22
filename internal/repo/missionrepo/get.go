package missionrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) GetList(ctx context.Context) (missions []models.Mission, err error) {
	err = r.db.WithContext(ctx).Preload("Cat").Preload("Targets").Find(&missions).Error
	return
}

func (r *repo) Get(ctx context.Context, id int64) (mission models.Mission, err error) {
	err = r.db.WithContext(ctx).Preload("Cat").Preload("Targets").First(&mission, id).Error
	return
}
