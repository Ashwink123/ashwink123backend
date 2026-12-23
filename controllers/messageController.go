package controllers

import (
	"log"
	"strings"

	"portfolio_server/initalizers"
	"portfolio_server/models"

	"github.com/gofiber/fiber/v2"
)

func Contact(c *fiber.Ctx) error {
	var body struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Message string `json:"message"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	body.Name = strings.TrimSpace(body.Name)
	body.Email = strings.TrimSpace(body.Email)
	body.Message = strings.TrimSpace(body.Message)

	if body.Name == "" || body.Email == "" || body.Message == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name, email, and message are required",
		})
	}

	comment := models.Contact{
		Name:    body.Name,
		Email:   body.Email,
		Message: body.Message,
	}

	if err := initalizers.DB.Create(&comment).Error; err != nil {
		log.Printf("Failed to save contact message: %v", err)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Unable to save your message",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": "message received",
	})
}
