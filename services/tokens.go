package services

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"log"
	"os"
	"time"
)

var secretKey = []byte(os.Getenv("JWT_SECRET_KEY"))

func CreateTokenAndCookie(c *fiber.Ctx, id int, name string) {
	content := jwt.MapClaims{
		"id":       id,
		"username": name,
		"exp":      time.Now().Add(time.Hour * 1).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, content)
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		log.Println(err)
	}

	loginCookie := new(fiber.Cookie)
	loginCookie.Name = "loginToken"
	loginCookie.Value = tokenString
	loginCookie.Expires = time.Now().Add(time.Hour * 1)
	loginCookie.HTTPOnly = true
	loginCookie.Secure = false

	c.Cookie(loginCookie)
}
