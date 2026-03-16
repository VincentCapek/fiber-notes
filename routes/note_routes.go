package routes

import (
	"fiber-notes/handlers"

	"github.com/gofiber/fiber/v3"
)

func RegisterNoteRoutes(api fiber.Router, noteHandler *handlers.NoteHandler) {
	notes := api.Group("/notes")

	notes.Get("/", noteHandler.ListNotes)
	notes.Get("/:id", noteHandler.GetByID)
	notes.Post("/", noteHandler.Create)
	notes.Put("/:id", noteHandler.Update)
	notes.Delete("/:id", noteHandler.Delete)
}