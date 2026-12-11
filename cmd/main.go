package main

import "github.com/TechAbraao/batch-upload/internal"

const PORT string = ":8080"

func main() {
	router := internal.SetupRouter()
	router.Run(PORT)
}
