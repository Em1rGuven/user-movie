package services

import (
	"github.com/gofiber/fiber/v2"
	"log"
	"movieStorage/database"
)

func AddMovie(c *fiber.Ctx) error {
	movieName := c.FormValue("movie_name")
	if movieName == "" {
		return c.JSON(fiber.Map{
			"message": "movie name cannot be empty!",
		})
	}

	userId := ParseToken(c)

	_, err := database.DB.Exec(`INSERT INTO movies (user_id, movie) VALUES (?, ?)`, userId, movieName)
	if err != nil {
		log.Println(err)
	}

	return c.JSON(fiber.Map{
		"message": "movie add success!",
	})
}

func DeleteMovie(c *fiber.Ctx) error {
	movieName := c.FormValue("movie_name")
	if movieName == "" {
		return c.JSON(fiber.Map{
			"message": "movie name cannot be empty!",
		})
	}

	userId := ParseToken(c)
	_, err := database.DB.Exec(`DELETE from movies WHERE user_id = ? AND movie=?`, userId, movieName)
	if err != nil {
		log.Println(err)
	}

	return c.JSON(fiber.Map{
		"message": "movie delete success!",
	})
}
