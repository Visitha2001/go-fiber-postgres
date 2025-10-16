package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/visitha2001/go-fiber-postgres/models"
	"gorm.io/gorm"
)

type BookHandler struct {
	DB *gorm.DB
}

type Book struct {
	Author    string `json:"author"`
	Title     string `json:"title"`
	Publisher string `json:"publisher"`
}

// CreateBook - POST /api/books
func (h *BookHandler) CreateBook(c *fiber.Ctx) error {
	book := Book{}
	if err := c.BodyParser(&book); err != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"message": "Invalid request",
			"error":   err.Error(),
		})
	}

	err := h.DB.Create(&book).Error
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create book",
			"error":   err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"status":  http.StatusCreated,
		"message": "Book created successfully",
		"data":    book,
	})
}

// GetBooks - GET /api/books
func (h *BookHandler) GetBooks(c *fiber.Ctx) error {
	var books []models.Books
	if err := h.DB.Find(&books).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch books",
			"error":   err.Error(),
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  http.StatusOK,
		"message": "Books fetched successfully",
		"data":    books,
	})
}

// GetBookByID - GET /api/books/:id
func (h *BookHandler) GetBookByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"message": "id is required",
		})
	}

	var book models.Books
	if err := h.DB.First(&book, id).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch book",
			"error":   err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  http.StatusOK,
		"message": "Book fetched successfully, id: " + id,
		"data":    book,
	})
}

// DeleteBook - DELETE /api/books/:id
func (h *BookHandler) DeleteBook(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"message": "id is required",
		})
	}

	if err := h.DB.Delete(&models.Books{}, id).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete book",
			"error":   err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  http.StatusOK,
		"message": "Book deleted successfully, id: " + id,
	})
}
