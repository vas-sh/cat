package mission

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

type repoer interface {
	Create(ctx context.Context, res *models.Mission) error
	RemoveMission(ctx context.Context, id int64) error
	MissionComplete(ctx context.Context, id int64) error
	TargetComplete(ctx context.Context, id int64) error
	UpdateNotes(ctx context.Context, notes string, id int64) error
	RemoveTarget(ctx context.Context, id int64) error
	AddTarget(ctx context.Context, id int64, target models.Target) error
	SetCat(ctx context.Context, cat models.Cat, id int64) error
	GetActiveMissions(ctx context.Context, cat models.Cat) (missions []models.Mission, err error)
	GetList(ctx context.Context) (missions []models.Mission, err error)
	Get(ctx context.Context, id int64) (mission models.Mission, err error)
}

type srv struct {
	repo repoer
}

func New(repo repoer) *srv {
	return &srv{repo: repo}
}
