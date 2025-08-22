package models

import "errors"

var (
	ErrBreedInvalid     = errors.New("breed is invalid")
	ErrValueEmpty       = errors.New("value can't be empty")
	ErrNumberOfTargets  = errors.New("incorrect number of targets")
	ErrMissionAssigned  = errors.New("mission assigned to the cat")
	ErrCompletedMission = errors.New("mission is completed")
	ErrCompletedTarget  = errors.New("target is completed")
	ErrDeleteLastTarget = errors.New("cannot delete the last target of mission")
	ErrCatHasMission    = errors.New("cat already has a mission")
)
