package missionhandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MissionComplete godoc
// @Summary     Complete mission
// @Description Marks mission as completed by ID
// @Tags        missions
// @Accept      json
// @Produce     json
// @Param       id path int true "Mission ID"
// @Success     204 {string} string "No Content"
// @Failure     400 {string} string "Bad Request"
// @Router      /mission/complete/{id} [patch]
func (h *handler) missionComplete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.MissionComplete(c, int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// TargetComplete godoc
// @Summary     Complete target
// @Description Marks target as completed by ID
// @Tags        missions
// @Accept      json
// @Produce     json
// @Param       id path int true "Target ID"
// @Success     204 {string} string "No Content"
// @Failure     400 {string} string "Bad Request"
// @Router      /mission/target/complete/{id} [patch]
func (h *handler) targetComplete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.TargetComplete(c, int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
