package internal

import (
  "net/http"
  "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
  router := gin.Default()

  router.GET("/api/ping", func(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
	  "message": "pong",
	})
  })

  router.GET("/api/users", func(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
	  "users": []string{"Alice", "Bob", "Charlie"},
	})
  })

  return router
}