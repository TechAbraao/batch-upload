package internal

import (
  "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
    router := gin.Default()
	api := router.Group("/api")

	db, err := ConnectDatabase(LoadDatabaseConfig())
	if err != nil {
		panic("Failed to connect to database!")
	}

	{
		api.GET("/ping", GetPing)
		
		//
		// Endpoint para buscar todos os usuários.
		//
		api.GET("/users", func(c *gin.Context) {
			GetUsers(c, db)
		})

		//
		// Endpoint para buscar um usuário pelo ID.
		//
		api.GET("/users/:id", func (c *gin.Context) {
			GetUserById(c, db)
		})

		//
		// Endpoint para criar um novo usuário.
		//
		api.POST("/users", func(c *gin.Context) {
			PostUser(c, db)
		})

		//
		// Endpoint para deletar um usuário pelo ID.
		//
		api.DELETE("/users/:id", func(c *gin.Context) {
			db = db.Debug()
			DeleteUserById(c, db)
		})

		api.POST("/users/batch", func(c *gin.Context) {
			PostUsersBatch(c, db)
		})

		api.GET("/users/batch", func(c *gin.Context) {
			GetAllBatchUpload(c, db)
		})

		api.GET("/users/batch/:id", func(c *gin.Context) {
			db = db.Debug()
			GetUploadBatchById(c, db)
		})
	}

    return router
}