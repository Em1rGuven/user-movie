package services

import "github.com/gofiber/fiber/v2"

func TokenCheck(c *fiber.Ctx) error {
	if c.Path() == "/" {
		return c.Next()
	}

	token := c.Cookies("loginToken")
	if token == "" {
		return c.JSON(fiber.Map{
			"message": "unauthorized! you cannot go further.",
		})
	}

	return c.Next()
}
