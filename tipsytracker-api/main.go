package main

import (
	"log"
	"net/http"
	"tipsytracker-api/db"
	"tipsytracker-api/handlers"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ No .env file found (using system env vars)")
	}

	db.SetupDBConn()
	defer db.CloseDB()

	log.Println("🚀 Server started (DB connected)")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/signup", handlers.HandleSignUp)
	mux.HandleFunc("/api/auth/login", handlers.HandleLogin)
	mux.HandleFunc("/api/events/create", handlers.HandleEventCreation)

	log.Fatal(http.ListenAndServe(":8080", mux))

}
