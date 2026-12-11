package internal

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "github.com/google/uuid"
)

func GetUsers(c *gin.Context) {
  users := []Users{
    {UUID: uuid.New().String(), Name: "John Doe", Password: "password123"},
    {UUID: uuid.New().String(), Name: "Jane Smith", Password: "securepass"},
  }

  ResponseSuccess(c, http.StatusOK, "Users retrieved successfully", users)
}

func PostUsers(c *gin.Context) {

}

func GetPing(c *gin.Context) {
  ResponseSuccess(c, http.StatusOK, "pong", nil)
}