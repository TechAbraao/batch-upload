package internal

import (
  "github.com/gin-gonic/gin"
)

func ResponseSuccess(c *gin.Context, message string) {
  c.JSON(200, gin.H{
	"message": message,
	"data": nil,
  })
}

func ResponseError(c *gin.Context, message string, data interface{}) {
  c.JSON(400, gin.H{
	"message": message,
	"data": data,
  })
}