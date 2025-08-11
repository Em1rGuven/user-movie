package services

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"log"
)

func ParseToken(c *fiber.Ctx) int {
	tokenString := c.Cookies("loginToken")
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil {
		log.Println(err)
	}

	id := claims["id"].(float64)
	return int(id)
}
