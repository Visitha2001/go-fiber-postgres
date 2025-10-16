package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/visitha2001/go-fiber-postgres/handlers"
)

func RegisterBookRoutes(app *fiber.App, handler *handlers.BookHandler) {
	api := app.Group("/api")
	api.Get("/books", handler.GetBooks)
	api.Get("/books/:id", handler.GetBookByID)
	api.Post("/books", handler.CreateBook)
	api.Delete("/books/:id", handler.DeleteBook)
}
