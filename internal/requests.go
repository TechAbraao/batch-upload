package internal

type RequestUser struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

type BatchUploadRequest struct {
	Users []RequestUser `json:"users" binding:"required,min=1,max=100,dive"`
}