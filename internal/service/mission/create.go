package mission

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) Create(ctx context.Context, body models.Mission) (models.Mission, error) {
	if len(body.Targets) < 1 || len(body.Targets) > 3 {
		return models.Mission{}, models.ErrNumberOfTargets
	}
	body.ID = 0
	if body.Cat != nil && body.Cat.ID > 0 {
		missions, err := s.repo.GetActiveMissions(ctx, *body.Cat)
		if err != nil {
			return models.Mission{}, err
		}
		if len(missions) > 0 {
			return models.Mission{}, models.ErrCatHasMission
		}
	}
	err := s.repo.Create(ctx, &body)
	return body, err
}
