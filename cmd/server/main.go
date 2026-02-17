package main

import (
	"log"
	"net/http"

	"go-auth-server/config"
	"go-auth-server/routes"
)

func main() {

	log.Println("Starting server...")

	config.LoadEnv()
	log.Println("Env loaded")

	config.ConnectDB()

	router := routes.SetupRoutes()

	log.Println("Server running on port:", config.AppConfig.Port)

	err := http.ListenAndServe(":"+config.AppConfig.Port, router)

	if err != nil {
		log.Fatal("Server failed:", err)
	}
}
