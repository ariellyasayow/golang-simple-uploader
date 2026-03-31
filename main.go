package main

import (
	"log"
	"net/http"
	"os"

	"tugas-upload/routes"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := routes.SetupRoutes()
	addr := ":" + port

	log.Println("server is running on port", port)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
