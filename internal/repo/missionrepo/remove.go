package missionrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) RemoveMission(ctx context.Context, id int64) error {
	var mission models.Mission
	err := r.db.First(&mission, id).Error
	if err != nil {
		return err
	}
	if mission.CatID != nil {
		return models.ErrMissionAssigned
	}
	return r.db.WithContext(ctx).Delete(models.Mission{}, "id = ?", id).Error
}

func (r *repo) RemoveTarget(ctx context.Context, id int64) error {
	var missions []models.Mission
	err := r.db.Where("id IN (SELECT mission_id FROM mission_targets WHERE target_id = ?)", id).Preload("Targets").Find(&missions).Error
	if err != nil {
		return err
	}
	for i := range missions {
		if len(missions[i].Targets) == 1 {
			return models.ErrDeleteLastTarget
		}
	}
	err = r.checkTargetCompleted(ctx, id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Delete(models.Target{}, "id = ?", id).Error
}

func (r *repo) checkTargetCompleted(ctx context.Context, id int64) error {
	var target models.Target
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&target).Error
	if err != nil {
		return err
	}
	if target.Completed {
		return models.ErrCompletedTarget
	}
	return nil
}
