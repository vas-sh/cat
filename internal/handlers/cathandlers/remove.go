package cathandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary      Remove cat
// @Description  Delete a cat by ID
// @Tags         cats
// @Param        id path int true "Cat ID"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /cat/{id} [delete]
func (h *handler) remove(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.srv.Remove(c.Request.Context(), int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
