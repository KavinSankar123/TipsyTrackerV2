package main

import (
	"log"

	"tipsytracker-api/db"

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
}
