package missionhandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vas-sh/cat/internal/models"
)

type notesUpdate struct {
	Notes string `json:"notes"`
}

// @Summary      Update notes
// @Description  Update notes for a target by ID
// @Tags         missions
// @Accept       json
// @Param        id path int true "Target ID"
// @Param        notes body notesUpdate true "Notes update"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /mission/target/notes/{id} [patch]
func (h *handler) updateNotes(c *gin.Context) {
	var body notesUpdate
	err := c.ShouldBindJSON(&body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.UpdateNotes(c, body.Notes, int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// @Summary      Add target
// @Description  Add a new target to mission
// @Tags         missions
// @Accept       json
// @Param        id path int true "Mission ID"
// @Param        target body models.Target true "Target data"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /mission/{id}/target [post]
func (h *handler) addTarget(c *gin.Context) {
	var body models.Target
	err := c.ShouldBindJSON(&body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.AddTarget(c.Request.Context(), int64(id), body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// @Summary      Set cat
// @Description  Set cat for mission
// @Tags         missions
// @Accept       json
// @Param        id path int true "Mission ID"
// @Param        cat body models.Cat true "Cat data"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /mission/{id}/cat [patch]
func (h *handler) setCat(c *gin.Context) {
	var body models.Cat
	err := c.ShouldBindJSON(&body)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.SetCat(c.Request.Context(), body, int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
