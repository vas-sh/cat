package cathandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary      Get cat by ID
// @Description  Get a single cat by its ID
// @Tags         cats
// @Produce      json
// @Param        id path int true "Cat ID"
// @Success      200 {object} models.Cat
// @Failure      400 {string} string "Bad request"
// @Router       /cat/{id} [get]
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

// @Summary      List cats
// @Description  Get all cats
// @Tags         cats
// @Produce      json
// @Success      200 {array} models.Cat
// @Failure      400 {string} string "Bad request"
// @Router       /cat [get]
func (h *handler) list(c *gin.Context) {
	cats, err := h.srv.List(c.Request.Context())
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, cats)
}
