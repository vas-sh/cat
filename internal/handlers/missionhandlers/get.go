package missionhandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary      Get mission by ID
// @Description  Get a mission by its ID
// @Tags         missions
// @Produce      json
// @Param        id path int true "Mission ID"
// @Success      200 {object} models.Mission
// @Failure      400 {string} string "Bad request"
// @Router       /mission/{id} [get]
func (h *handler) get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	cat, err := h.srv.Get(c.Request.Context(), int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, cat)
}

// @Summary      List missions
// @Description  Get all missions
// @Tags         missions
// @Produce      json
// @Success      200 {array} models.Mission
// @Failure      400 {string} string "Bad request"
// @Router       /mission [get]
func (h *handler) list(c *gin.Context) {
	cats, err := h.srv.GetList(c.Request.Context())
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, cats)
}
