package main

import (
	"log"

	"portfolio_server/initalizers"
	"portfolio_server/models"
)

func main() {
	initalizers.LoadEnvVariables()
	initalizers.ConnectToDB()

	if err := initalizers.DB.AutoMigrate(&models.Contact{}); err != nil {
		log.Fatal("Database migration failed: ", err)
	}

	log.Println("Database migration completed successfully")
}
