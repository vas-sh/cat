package missionhandlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vas-sh/cat/internal/models"
)

// @Summary      Create mission
// @Description  Create a new mission
// @Tags         missions
// @Accept       json
// @Produce      json
// @Param        mission body models.Mission true "Mission data"
// @Success      200 {object} models.Mission
// @Failure      400 {string} string "Bad request"
// @Router       /mission [post]
func (h *handler) create(c *gin.Context) {
	var body models.Mission
	err := c.ShouldBindJSON(&body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	mission, err := h.srv.Create(c.Request.Context(), body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, mission)
}
