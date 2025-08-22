package mission

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) UpdateNotes(ctx context.Context, notes string, id int64) error {
	return s.repo.UpdateNotes(ctx, notes, id)
}

func (s *srv) AddTarget(ctx context.Context, id int64, target models.Target) error {
	return s.repo.AddTarget(ctx, id, target)
}

func (s *srv) SetCat(ctx context.Context, cat models.Cat, id int64) error {
	missions, err := s.repo.GetActiveMissions(ctx, cat)
	if err != nil {
		return err
	}
	if len(missions) > 0 {
		return models.ErrCatHasMission
	}
	return s.repo.SetCat(ctx, cat, id)
}
