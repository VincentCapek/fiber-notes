package handlers

import (
	"fiber-notes/storage"
	"strconv"
	"strings"
	"github.com/gofiber/fiber/v3"
)

type NoteHandler struct {
	store storage.NoteStore
}

type CreateNoteInput  struct {
	Title string `json:"title"`
	Content string `json:"content"`
}

type UpdateNoteInput struct {
	Title string `json:"title"`
	Content string `json:"content"`
}

func NewNoteHandler(store storage.NoteStore) *NoteHandler {
	return &NoteHandler{store: store}
}

func (h *NoteHandler) ListNotes(c fiber.Ctx) error {
	notes := h.store.List()

	return c.JSON(fiber.Map{
		"notes": notes,
	})
}

func (h *NoteHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	note, err := h.store.GetById(id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "note not found")
	}

	return c.JSON(fiber.Map{
		"note": note,
	})
}

func (h *NoteHandler) Create(c fiber.Ctx) error {
	if !c.HasBody() {
		return fiber.NewError(fiber.StatusBadRequest, "request body is required")
	}

	var input CreateNoteInput
	if err := c.Bind().Body(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid input")
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" {
		return fiber.NewError(fiber.StatusBadRequest, "title is required")
	}

	note := h.store.Create(input.Title, input.Content)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "note created successfully",
		"data": note,
	})
}

func (h *NoteHandler) Update(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	var input UpdateNoteInput
	if err := c.Bind().Body(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid input")
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" {
		return fiber.NewError(fiber.StatusBadRequest, "title is required")
	}

	note, err := h.store.Update(id, input.Title, input.Content)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "note not found")
	}
	
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "note updated successfully",
		"data": note,
	})
}

func (h *NoteHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	err = h.store.Delete(id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "note not found")
	}

	return c.JSON(fiber.Map{
		"message": "note deleted successfully",
	})
}