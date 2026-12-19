package main

import (
	"fmt"

	"github.com/TechAbraao/batch-upload/internal"
	"github.com/joho/godotenv"
)

const PORT string = ":8080"

func main() {

	err := godotenv.Load()

	fmt.Printf("Host: %s\n", internal.LoadDatabaseConfig().Host)
	fmt.Printf("Port: %s\n", internal.LoadDatabaseConfig().Port)
	fmt.Printf("User: %s\n", internal.LoadDatabaseConfig().User)
	fmt.Printf("DBName: %s\n", internal.LoadDatabaseConfig().DBName)

    if err != nil {
        panic("Error loading .env")
    }

	db, err := internal.ConnectDatabase(internal.LoadDatabaseConfig())
	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		panic("Failed to connect to database!")
	}

	if db.Migrator().HasColumn(&internal.User{}, "password") {
		if err := db.Migrator().DropColumn(&internal.User{}, "password"); err != nil {
			panic(fmt.Errorf("failed to remove persisted user passwords: %w", err))
		}
	}

	errUser := db.AutoMigrate(&internal.User{})
	if errUser != nil {
		panic("Failed to migrate database!")
	}

	errBatchHistory := db.AutoMigrate(&internal.BatchHistory{})
	if errBatchHistory != nil {
		panic("Failed to migrate database!")
	}

	fmt.Println("Database connected successfully!")

	router := internal.SetupRouter()
	router.Run(PORT)
}
