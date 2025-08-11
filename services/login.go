package services

import (
	"database/sql"
	"errors"
	"github.com/gofiber/fiber/v2"
	"log"
	"movieStorage/database"
)

func Login(c *fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	id, ok := CheckLogin(username, password)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "invalid username or password!",
		})
	}

	CreateTokenAndCookie(c, id, username)

	return c.JSON(fiber.Map{
		"message": "success!",
	})
}

func CheckLogin(name string, pass string) (int, bool) {
	var check string
	var id int
	err := database.DB.QueryRow("SELECT id, username FROM users WHERE username = ? AND password = ?", name, pass).Scan(&id, &check)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return -1, false
		}

		log.Println(err)
	}
	return id, true
}
