package internal

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "github.com/google/uuid"
  "strings"
)

func GetUsers(c *gin.Context) {
  users := []Users{
    {Id: uuid.New().String(), Name: "John Doe", Password: "password123"},
    {Id: uuid.New().String(), Name: "Jane Smith", Password: "securepass"},
  }

  ResponseSuccess(c, http.StatusOK, "Usuários recuperados com sucesso", users)
}

func PostUser(c *gin.Context) {
  const maxCaracteresUserName = 3
  const maxCaracteresPassword = 6

  var requestUser RequestUser
  if err := c.ShouldBindJSON(&requestUser); err != nil {
    ResponseError(c, http.StatusBadRequest, "Payload da requisição inválido", ParseBindError(err))
    return
  }

  if len(requestUser.Name) < maxCaracteresUserName || strings.TrimSpace(requestUser.Name) == "" {
    ResponseError(c, http.StatusBadRequest, "O nome deve ter pelo menos 3 caracteres e não pode estar vazio", nil)
    return
  }

  if len(requestUser.Password) < maxCaracteresPassword || strings.TrimSpace(requestUser.Password) == "" {
    ResponseError(c, http.StatusBadRequest, "A senha deve ter pelo menos 6 caracteres e não pode estar vazio", nil)
    return
  }

  newUser := Users{
    Id: uuid.New().String(),
    Name: requestUser.Name,
    Password: requestUser.Password,
  }

  ResponseSuccess(c, http.StatusCreated, "Usuário criado com sucesso", newUser)
}

func PostUsersBatch(c *gin.Context) { 
  // Função para criar usuários em lote 
 }

func GetPing(c *gin.Context) {
  ResponseSuccess(c, http.StatusOK, "pong", nil)
}