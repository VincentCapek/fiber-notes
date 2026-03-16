package main

import (
	"fiber-notes/handlers"
	"fiber-notes/middleware"
	"fiber-notes/routes"
	"fiber-notes/storage"
	"log"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func main() {
	app := fiber.New()

	store := storage.NewMemoryStore()
	noteHandler := handlers.NewNoteHandler(store)

	app.Use(recover.New())
	app.Use(middleware.SimpleLogger())

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello, World!",
			"status": "ok",
		})
	})

	api := app.Group("/api")
	routes.RegisterNoteRoutes(api, noteHandler)

	log.Fatal(app.Listen(":3000"))
}