package internal

import (
  "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
    router := gin.Default()
	api := router.Group("/api")

	{
		api.GET("/ping", GetPing)
		api.GET("/users", GetUsers)
		api.POST("/users", PostUser)
		api.DELETE("/users/:id", nil)
		api.POST("/users/batch", PostUsersBatch)
	}

    return router
}