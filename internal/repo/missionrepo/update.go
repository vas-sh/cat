package missionrepo

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (r *repo) UpdateNotes(ctx context.Context, notes string, id int64) error {
	var count struct {
		Cnt int64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(1) AS cnt
		FROM mission_targets AS mt
			JOIN missions AS m 
			ON m.id = mt.mission_id
		WHERE m.completed = true AND mt.target_id = ?
	`, id).Scan(&count).Error
	if err != nil {
		return err
	}
	if count.Cnt > 0 {
		return models.ErrCompletedMission
	}
	err = r.checkTargetCompleted(ctx, id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Model(models.Target{}).
		Updates(map[string]any{"notes": notes}).Error
}

func (r *repo) AddTarget(ctx context.Context, id int64, target models.Target) error {
	var mission models.Mission
	err := r.db.WithContext(ctx).Where("id = ?", id).Preload("Targets").First(&mission).Error
	if err != nil {
		return err
	}
	if mission.Completed {
		return models.ErrCompletedMission
	}
	if len(mission.Targets) >= 3 {
		return models.ErrNumberOfTargets
	}
	return r.db.WithContext(ctx).Model(&mission).Association("Targets").Append([]models.Target{target})
}

func (r *repo) SetCat(ctx context.Context, cat models.Cat, id int64) error {
	return r.db.WithContext(ctx).Model(models.Mission{}).Where("id = ?", id).Updates(map[string]any{"cat_id": cat.ID}).Error
}

func (r *repo) GetActiveMissions(ctx context.Context, cat models.Cat) (missions []models.Mission, err error) {
	err = r.db.WithContext(ctx).Where("cat_id  = ? AND completed = false", cat.ID).Find(&missions).Error
	return
}
