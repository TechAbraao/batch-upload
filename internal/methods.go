package internal

import (
	"log"
	"net/http"
	"strings"
	"time"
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

	if ParseUUID(c, userId) != true {
		return
	}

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

func PostUsersBatch(c *gin.Context, db *gorm.DB) {
	request := BatchUploadRequest{}

	if err := c.ShouldBindJSON(&request); err != nil {
		ResponseError(c, http.StatusBadRequest, "Payload da requisição inválido", ParseBindError(err))
		return
	}

	totalUsers := len(request.Users)
	log.Println("Total de usuários no batch:", totalUsers)
	
	// Aqui vai estar os usuários criados com sucesso
	var usersSucessfullyCreated []Users
	// Aqui vai estar os usuários que falharam ao serem criados
	var usersFailed []ResponseErrorsBatch

	for index, user := range request.Users {
		dbUser := Users{}


		// Essas duas verificação podiam ser uma única, correto?!!
		// Verifica se o nome já existe
		userExists := db.First(&dbUser, "name = ?", user.Name)
		if userExists.Error == nil {
			log.Println("Usuário já existe:", user.Name)
			usersFailed = append(usersFailed, ResponseErrorsBatch{
				Index:  index,
				Reason: "Usuário '" + user.Name + "' já existe",
			})
			continue
		}

		// Verifica se o e-mail já existe
		emailExists := db.First(&dbUser, "email = ?", user.Email)
		if emailExists.Error == nil {
			log.Println("E-mail já cadastrado:", user.Email)
			usersFailed = append(usersFailed, ResponseErrorsBatch{
				Index:  index,
				Reason: "E-mail '" + user.Email + "' já cadastrado",
			})
			continue
		}
		// Até aqui olha!!!

		userToCreate := Users{
			Id:    uuid.New().String(),
			Name:  user.Name,
			Email: user.Email,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),	
		}

		if err := db.Create(&userToCreate).Error; err != nil {
			usersFailed = append(usersFailed, ResponseErrorsBatch{
				Index:  index,
				Reason: "Erro ao criar usuário",
			})
			continue
		}

		usersSucessfullyCreated = append(usersSucessfullyCreated, userToCreate)
	}

	// Dinâmica dos Status do UPLOAD
	statusUpload := BatchStatusCompleted
	switch {
	case len(usersSucessfullyCreated) == 0:
		statusUpload = BatchStatusFailed
	case len(usersFailed) > 0:
		statusUpload = BatchStatusPartiallyCompleted
	}

	// Salvar o histórico do upload
	batchHistoryUUID := uuid.New().String()
	var defaultUserUploadBy string = "system"
	batchHistoryCreate := BatchHistory{
		Id: batchHistoryUUID,
		Total: totalUsers,
		Success: len(usersSucessfullyCreated),
		Failed: len(usersFailed),
		Status: statusUpload,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UploadBy: defaultUserUploadBy,
	}

	if err := db.Create(&batchHistoryCreate).Error; err != nil {
		ResponseError(c, 500, "Erro ao salvar histórico", err)
		return 
	}

	ResponseBatchUpload(
		c,
		batchHistoryUUID,
		totalUsers,
		len(usersSucessfullyCreated),
		len(usersFailed),
		usersFailed,
		statusUpload,
		usersSucessfullyCreated,
	)
}

func DeleteUserById(c *gin.Context, db *gorm.DB) {
	userId := c.Param("id")
	log.Println("Deletando usuário com ID:", userId)

	if ParseUUID(c, userId) != true {
		return
	}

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

func GetAllBatchUpload(c *gin.Context, db *gorm.DB) {
	batchHistoryFromDB := []BatchHistory{}
	result := db.Find(&batchHistoryFromDB)

	if result.Error != nil {
		ResponseError(c, http.StatusInternalServerError, "Erro ao recuperar histórico de batch do banco de dados", result.Error)
		return
	}
	ResponseSuccess(c, http.StatusOK, "Histórico de uploads recuperados com sucesso", batchHistoryFromDB)
}

func GetUploadBatchById(c *gin.Context, db *gorm.DB) {
	uploadBatchId := c.Param("id")

	if ParseUUID(c, uploadBatchId) != true {
		return
	}

	log.Printf("Buscando upload com ID %v\n", uploadBatchId)

	uploadFromDB := BatchHistory{}
	result := db.First(&uploadFromDB, "id = ?", uploadBatchId)
	if result.Error != nil {
		log.Printf("Erro ao buscar upload: %v\n", result.Error)
		ResponseError(c, http.StatusNotFound, "Upload não encontrado", result.Error)
		return
	}
	log.Printf("Upload encontrado: %v\n", uploadFromDB)
	ResponseSuccess(c, http.StatusOK, "Upload recuperado com sucesso", uploadFromDB)
}