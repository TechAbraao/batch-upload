package main

import "github.com/TechAbraao/batch-upload/internal"

func main() {
	router := internal.SetupRouter()
	router.Run(":8080")
}
