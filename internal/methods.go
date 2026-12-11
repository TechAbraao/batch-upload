package internal

import (
  "github.com/gin-gonic/gin"
)

func GetUsers(c *gin.Context) {
  users := []string{"Alice", "Bob", "Charlie"}

  c.JSON(200, gin.H{
	"message": "Users retrieved successfully",
	"data": users,
  })
}

func GetPing(c *gin.Context) {
	
  c.JSON(200, gin.H{
	"message": "pong",
	"data": nil,
  })
}