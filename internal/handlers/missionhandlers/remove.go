package missionhandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary      Delete mission
// @Description  Remove a mission by ID
// @Tags         missions
// @Param        id path int true "Mission ID"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /mission/{id} [delete]
func (h *handler) removeMission(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.RemoveMission(c.Request.Context(), int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// @Summary      Delete target
// @Description  Remove a target from mission by target ID
// @Tags         missions
// @Param        id path int true "Target ID"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /mission/target/{id} [delete]
func (h *handler) removeTarget(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.RemoveTarget(c.Request.Context(), int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
