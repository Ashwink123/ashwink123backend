package controllers

import (
	"portfolio_server/initalizers"
	"portfolio_server/models"

	"github.com/gofiber/fiber/v2"
)

func Contact(c *fiber.Ctx) error {
	var body struct {
		Name    string
		Email   string
		Message string
	}

	// Bind the request body to the body struct
	err := c.BodyParser(&body)
	if err != nil {
		return err
	}

	// Create a new contact model instance
	comment := models.Contact{Name: body.Name, Email: body.Email, Message: body.Message}

	// Attempt to create the contact record in the database
	err = initalizers.DB.Create(&comment).Error
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": "message received"})
}
