package internal

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	Id        string         `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string         `gorm:"unique;not null" json:"name"`
	Email     string         `gorm:"unique" json:"email"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type BatchHistory struct {
	Id        string         `gorm:"type:uuid;primaryKey" json:"id"`
	Total     int            `gorm:"not null" json:"total"`
	Success   int            `gorm:"not null" json:"success"`
	Failed    int            `gorm:"not null" json:"failed"`
	UploadBy  string         `gorm:"not null" json:"upload_by"`
	Status    string         `gorm:"not null" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
