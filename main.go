package main

import (
	"github.com/gofiber/fiber/v2"
	"log"
	"movieStorage/database"
	"movieStorage/services"
)

func main() {
	database.Init()
	app := fiber.New()

	app.Post("/signup", services.SignUp)
	app.Post("/login", services.Login)
	app.Get("/logout", services.TokenCheck, services.Logout)

	app.Post("/add", services.TokenCheck, services.AddMovie)
	app.Post("/delete", services.TokenCheck, services.DeleteMovie)

	app.Get("/list", services.TokenCheck, services.Print)

	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}
