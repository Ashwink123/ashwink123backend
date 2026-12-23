package main

import (
	"log"
	"os"

	"portfolio_server/controllers"
	"portfolio_server/initalizers"
	"portfolio_server/models"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func init() {
	initalizers.LoadEnvVariables()
	initalizers.ConnectToDB()

	if err := initalizers.DB.AutoMigrate(&models.Contact{}); err != nil {
		log.Fatal("Database migration failed: ", err)
	}

	log.Println("Database migration completed successfully")
}

func main() {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://ashwink123.github.io",
		AllowMethods:     "POST, OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept",
		AllowCredentials: false,
		MaxAge:           3600,
	}))

	app.Post("/contact", controllers.Contact)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(app.Listen(":" + port))
}
