package internal

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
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

	var requestUser RequestUser
	if err := c.ShouldBindJSON(&requestUser); err != nil {
		ResponseError(c, http.StatusBadRequest, "Payload da requisição inválido", ParseBindError(err))
		return
	}

	if len(requestUser.Name) < maxCaracteresUserName || strings.TrimSpace(requestUser.Name) == "" {
		ResponseError(c, http.StatusBadRequest, "O nome deve ter pelo menos 3 caracteres e não pode estar vazio", nil)
		return
	}

	if strings.TrimSpace(requestUser.Email) == "" {
		ResponseError(c, http.StatusBadRequest, "O e-mail não pode estar vazio", nil)
		return
	}

	dbUser := Users{}
	userExists := db.First(&dbUser, "name = ?", requestUser.Name)
	if userExists.Error == nil {
		ResponseError(c, http.StatusConflict, "Usuário já existe", nil)
		return
	}

	emailExists := db.First(&dbUser, "email = ?", requestUser.Email)
	if emailExists.Error == nil {
		ResponseError(c, http.StatusConflict, "E-mail já cadastrado", nil)
		return
	}

	user := User{
		Id:    uuid.New().String(),
		Name:  requestUser.Name,
		Email: requestUser.Email,
	}

	if err := db.Create(&user).Error; err != nil {
		ResponseError(c, http.StatusInternalServerError, "Erro ao criar usuário", err)
		return
	}

	ResponseSuccess(c, http.StatusCreated, "Usuário criado com sucesso", user)
}

func PostUsersBatch(c *gin.Context) {
	request := BatchUploadRequest{}
	if err := c.ShouldBindJSON(&request); err != nil {
		ResponseError(c, http.StatusBadRequest, "Payload da requisição inválido", ParseBindError(err))
		return
	}
	ResponseBatchUpload(c, request.Users)
}

func DeleteUserById(c *gin.Context, db *gorm.DB) {
	userId := c.Param("id")
	log.Println("Deletando usuário com ID:", userId)

	// db.Unscoped().Delete(&User{}, "id = ?", userId) -> Faz a deleção física do registro, removendo-o permanentemente do banco de dados.
	userDeleted := db.Unscoped().Delete(&User{}, "id = ?", userId)
	log.Println("Resultado da deleção:", userDeleted)

	if userDeleted.Error != nil {
		ResponseError(c, http.StatusInternalServerError, "Erro ao deletar usuário", userDeleted.Error)
		return
	}

	if userDeleted.RowsAffected == 0 {
		log.Println("Quantidade de colunas afetadas:", userDeleted.RowsAffected)
		ResponseError(c, http.StatusNotFound, "Usuário não encontrado", nil)
		return
	}

	ResponseSuccess(c, http.StatusOK, "Usuário deletado com sucesso", nil)
}

func GetPing(c *gin.Context) {
	ResponseSuccess(c, http.StatusOK, "pong", nil)
}
