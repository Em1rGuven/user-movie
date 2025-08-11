package services

import (
	"github.com/gofiber/fiber/v2"
	"time"
)

func Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:    "loginToken",
		MaxAge:  -1,
		Expires: time.Unix(0, 0),
	})

	return c.JSON(fiber.Map{
		"message": "logged out successfully!",
	})
}
