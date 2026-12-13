package internal

import (
	"time"
	"gorm.io/gorm"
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
	// Infos	 string         `gorm:"type:text" json:"infos"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}