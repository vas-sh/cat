package mission

import "context"

func (s *srv) RemoveMission(ctx context.Context, id int64) error {
	return s.repo.RemoveMission(ctx, id)
}

func (s *srv) RemoveTarget(ctx context.Context, id int64) error {
	return s.repo.RemoveTarget(ctx, id)
}
