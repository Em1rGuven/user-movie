package services

import (
	"github.com/gofiber/fiber/v2"
	"log"
	"movieStorage/database"
	"movieStorage/types"
)

func Print(c *fiber.Ctx) error {
	usersId := ParseToken(c)
	rows, err := database.DB.Query("select id, movie from movies where user_id=?", usersId)
	if err != nil {
		log.Println(err)
	}

	var movies []types.Movie
	for rows.Next() {
		var m types.Movie
		if err := rows.Scan(&(m.ID), &(m.Name)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "unknown server error",
			})
		}

		movies = append(movies, m)
	}

	return c.JSON(movies)
}
