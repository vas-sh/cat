package cat

import "context"

func (s *srv) Update(ctx context.Context, salary float32, id int64) error {
	return s.repo.Update(ctx, salary, id)
}
