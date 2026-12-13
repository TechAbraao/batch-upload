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

func ResponseBatchUpload(
  c *gin.Context, total int, sucess int, failed int, errors []ResponseErrorsBatch,

  ) {
  c.JSON(200, gin.H{
    "batch_id": "",
    "total": total,
    "success": sucess,
    "failed": failed,
    "errors": errors,
  })
}

type ResponseErrorsBatch struct {
	Index int    `json:"index"`
	Reason string `json:"reason"`
}