package main

import (
	"github.com/joho/godotenv"
	"fmt"
	"github.com/TechAbraao/batch-upload/internal"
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

	err = db.AutoMigrate(&internal.User{})
	if err != nil {
		panic("Failed to migrate database!")
	}

	fmt.Println("Database connected successfully!")

	router := internal.SetupRouter()
	router.Run(PORT)
}
