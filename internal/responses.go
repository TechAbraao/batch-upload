package internal

import (
  "github.com/gin-gonic/gin"
)

func ResponseSuccess(c *gin.Context, statusCode int, message string, data any) {
  c.JSON(statusCode, gin.H{
	"message": message,
	"data": data,
  })
}

func ResponseError(c *gin.Context, statusCode int, message string, data any) {
  c.JSON(statusCode, gin.H{
	"message": message,
	"error": data,
  })
}