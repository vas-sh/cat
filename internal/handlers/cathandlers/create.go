package cathandlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vas-sh/cat/internal/models"
)

// @Summary      Create a cat
// @Description  Create a new cat record
// @Tags         cats
// @Accept       json
// @Produce      json
// @Param        cat body models.Cat true "Cat data"
// @Success      200 {object} models.Cat
// @Failure      400 {string} string "Bad request"
// @Router       /cat [post]
func (h *handler) create(c *gin.Context) {
	var body models.Cat
	err := c.ShouldBindJSON(&body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	cat, err := h.srv.Create(c.Request.Context(), body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, cat)
}
