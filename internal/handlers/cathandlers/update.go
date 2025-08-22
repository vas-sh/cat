package cathandlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type salaryBody struct {
	Salary float32 `json:"salary"`
}

// @Summary      Update cat salary
// @Description  Update the salary field of a cat
// @Tags         cats
// @Accept       json
// @Param        id path int true "Cat ID"
// @Param        salary body salaryBody true "Salary update"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad request"
// @Router       /cat/{id} [patch]
func (h *handler) update(c *gin.Context) {
	var body salaryBody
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
	err = h.srv.Update(c, body.Salary, int64(id))
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
