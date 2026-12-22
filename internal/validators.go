package internal

import (
	"github.com/google/uuid"
	"net/http"
	"github.com/gin-gonic/gin"
)

func ParseUUID(c *gin.Context, uuidValidate string) (bool) {
	if _, err := uuid.Parse(uuidValidate); err != nil {
		ResponseError(c, http.StatusBadRequest, "ID de Upload inválido", nil)
		return false
	}
	return true
}