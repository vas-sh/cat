package cat

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

type repoer interface {
	Create(ctx context.Context, res *models.Cat) error
	Remove(ctx context.Context, id int64) error
	Update(ctx context.Context, salary float32, id int64) error
	List(ctx context.Context) ([]models.Cat, error)
	Get(ctx context.Context, id int64) (models.Cat, error)
}

type breeder interface {
	Validate(ctx context.Context, breed string) (bool, error)
}

type srv struct {
	repo  repoer
	breed breeder
}

func New(repo repoer, breed breeder) *srv {
	return &srv{
		repo:  repo,
		breed: breed,
	}
}
