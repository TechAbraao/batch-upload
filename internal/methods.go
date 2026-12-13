package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

func GetUsers(c *gin.Context, db *gorm.DB) {

	usersFromDB := []Users{}
	result := db.Find(&usersFromDB)
	if result.Error != nil {
		ResponseError(c, http.StatusInternalServerError, "Erro ao recuperar usuários do banco de dados", result.Error)
		return
	}

	ResponseSuccess(c, http.StatusOK, "Usuários recuperados com sucesso", usersFromDB)
}

func GetUserById(c *gin.Context, db *gorm.DB) {
	userId := c.Param("id")
	userFromDB := Users{}

	result := db.First(&userFromDB, "id = ?", userId)
	if result.Error != nil {
		ResponseError(c, http.StatusNotFound, "Usuário não encontrado", result.Error)
		return
	}

	ResponseSuccess(c, http.StatusOK, "Usuário recuperado com sucesso", userFromDB)
}

func PostUser(c *gin.Context, db *gorm.DB) {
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

	dbUser := Users{}
	userExists := db.First(&dbUser, "name = ?", requestUser.Name)
	if userExists.Error == nil {
		ResponseError(c, http.StatusConflict, "Usuário já existe", nil)
		return
	}

	user := User{
		Id:       uuid.New().String(), 
		Name:     requestUser.Name,
		Password: requestUser.Password,
	}

	if err := db.Create(&user).Error; err != nil {
		ResponseError(c, http.StatusInternalServerError, "Erro ao criar usuário", err)
		return
	}

	ResponseSuccess(c, http.StatusCreated, "Usuário criado com sucesso", user)
}

func PostUsersBatch(c *gin.Context) {
	// Função para criar usuários em lote
}

func GetPing(c *gin.Context) {
	ResponseSuccess(c, http.StatusOK, "pong", nil)
}
