package internal

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func ConnectDatabase(config DatabaseConfig) (*gorm.DB, error) {
	dsn := "host=" + config.Host + " user=" + config.User + " password=" + config.Password + " dbname=" + config.DBName + " port=" + config.Port + " sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}
	
	return db, nil
}

