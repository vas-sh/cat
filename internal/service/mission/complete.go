package mission

import "context"

func (s *srv) MissionComplete(ctx context.Context, id int64) error {
	return s.repo.MissionComplete(ctx, id)
}

func (s *srv) TargetComplete(ctx context.Context, id int64) error {
	return s.repo.TargetComplete(ctx, id)
}
