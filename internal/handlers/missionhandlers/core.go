package missionhandlers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/vas-sh/cat/internal/models"
)

type serviceer interface {
	Create(ctx context.Context, body models.Mission) (models.Mission, error)
	RemoveMission(ctx context.Context, id int64) error
	MissionComplete(ctx context.Context, id int64) error
	TargetComplete(ctx context.Context, id int64) error
	UpdateNotes(ctx context.Context, notes string, id int64) error
	RemoveTarget(ctx context.Context, id int64) error
	AddTarget(ctx context.Context, id int64, target models.Target) error
	SetCat(ctx context.Context, cat models.Cat, id int64) error
	GetList(ctx context.Context) ([]models.Mission, error)
	Get(ctx context.Context, id int64) (models.Mission, error)
}

type handler struct {
	srv serviceer
}

func New(srv serviceer) *handler {
	return &handler{
		srv: srv,
	}
}

func (h *handler) Register(r *gin.RouterGroup) {
	router := r.Group("mission")
	router.POST("", h.create)
	router.DELETE("/:id", h.removeMission)
	router.PATCH("/complete/:id", h.missionComplete)
	router.PATCH("/target/complete/:id", h.targetComplete)
	router.PATCH("/target/notes/:id", h.updateNotes)
	router.DELETE("/target/:id", h.removeTarget)
	router.POST("/:id/target", h.addTarget)
	router.PATCH("/:id/cat", h.setCat)
	router.GET("", h.list)
	router.GET("/:id", h.get)
}
