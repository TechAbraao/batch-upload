package internal

import (
  "github.com/gin-gonic/gin"
)

func ResponseSuccess(c *gin.Context, statusCode int, message string, data any) {
  c.JSON(statusCode, gin.H{
	"message": message,
	"data": data,
  "pagination": gin.H{
      "total": 0,
      "page": 0,
      "limit": 0,
    },
  })
}

func ResponseError(c *gin.Context, statusCode int, message string, data any) {
  c.JSON(statusCode, gin.H{
	"message": message,
	"error": data,
  })
}

func ResponseBatchUpload(c *gin.Context, batchUsers any) {
  c.JSON(200, gin.H{
    "batch_id": "",
    "total": 0,
    "success": 0,
    "users": batchUsers,
    "failed": 0,
    "errors": []ResponseErrorsBatch{},
  })
}