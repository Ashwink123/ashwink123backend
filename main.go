package main

import (
	"os"
	"portfolio_server/controllers"
	"portfolio_server/initalizers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func init() {
	initalizers.LoadEnvVariables()
	initalizers.ConnectToDB()
}

func main() {
	app := fiber.New()

	corsConfig := cors.New(cors.Config{
		AllowOrigins:     "*", // Allow all origins (change as needed)
		AllowMethods:     "POST",
		AllowHeaders:     "Origin, Content-Type, Accept",
		AllowCredentials: false,
		MaxAge:           3600, // Cache CORS preflight results for 1 hour
	})

	app.Use(corsConfig)

	app.Post("/contact", controllers.Contact)

	PORT := os.Getenv("PORT")
	app.Listen(PORT)

}
