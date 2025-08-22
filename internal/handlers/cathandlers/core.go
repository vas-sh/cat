package cathandlers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/vas-sh/cat/internal/models"
)

type serviceer interface {
	Create(ctx context.Context, body models.Cat) (models.Cat, error)
	Remove(ctx context.Context, id int64) error
	Update(ctx context.Context, salary float32, id int64) error
	List(ctx context.Context) ([]models.Cat, error)
	Get(ctx context.Context, id int64) (models.Cat, error)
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
	router := r.Group("cat")
	router.POST("", h.create)
	router.DELETE("/:id", h.remove)
	router.PATCH("/:id", h.update)
	router.GET("", h.list)
	router.GET("/:id", h.get)
}
