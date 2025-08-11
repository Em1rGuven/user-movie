package services

import (
	"database/sql"
	"errors"
	"github.com/gofiber/fiber/v2"
	"log"
	"movieStorage/database"
	"strings"
)

func SignUp(c *fiber.Ctx) error {
	username := strings.ReplaceAll(c.FormValue("username"), " ", "")
	password := strings.ReplaceAll(c.FormValue("password"), " ", "")

	if username == "" || password == "" {
		return c.JSON(fiber.Map{
			"success": "please input username and password!",
		})
	}

	if !CheckUsername(username) {
		return c.JSON(fiber.Map{
			"message": "this username is already taken, please try an another name.",
		})
	}

	res, err := database.DB.Exec(`INSERT INTO users (username, password) VALUES (?, ?)`, username, password)
	if err != nil {
		log.Println(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Println(err)
	}

	CreateTokenAndCookie(c, int(id), username)

	return c.JSON(fiber.Map{
		"message": "sign up success!",
	})
}

func CheckUsername(name string) bool {
	text := ""
	err := database.DB.QueryRow("SELECT username FROM users WHERE username = ?", name).Scan(&text)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return true
		}

		log.Println(err)
	}
	return false
}
