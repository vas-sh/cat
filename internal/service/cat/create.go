package cat

import (
	"context"

	"github.com/vas-sh/cat/internal/models"
)

func (s *srv) Create(ctx context.Context, body models.Cat) (models.Cat, error) {
	valid, err := s.breed.Validate(ctx, body.Breed)
	if err != nil {
		return models.Cat{}, err
	}
	if !valid {
		return models.Cat{}, models.ErrBreedInvalid
	}
	body.ID = 0
	err = s.repo.Create(ctx, &body)
	return body, err
}
