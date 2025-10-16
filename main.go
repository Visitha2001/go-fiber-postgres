package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

type Book struct {
	Author    string `json:"author"`
	Title     string `json:"title"`
	Publisher string `json:"publisher"`
}

func (r *Repository) createBook(context *fiber.Ctx) error {
	book := Book{}
	err := context.BodyParser(&book)
	if err != nil {
		context.Status(http.StatusUnprocessableEntity).JSON(&fiber.Map{
			"message": "Invalid request, Request Failed",
			"error":   err.Error(),
		})
		return err
	}
	err = r.DB.Create(&book).Error
	if err != nil {
		context.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Failed to create book",
			"error":   err.Error(),
		})
		return err
	}
	context.Status(http.StatusCreated).JSON(&fiber.Map{
		"status":  http.StatusCreated,
		"message": "Book created successfully",
		"data":    book,
	})
	return nil
}

func (r *Repository) getBooks(context *fiber.Ctx) error {
	BookModels := &[]models.Books{}
	err := r.DB.Find(&BookModels).Error
	if err != nil {
		context.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Failed to get books",
			"error":   err.Error(),
		})
		return err
	}
	context.Status(http.StatusOK).JSON(&fiber.Map{
		"status":  http.StatusOK,
		"message": "Books fetched successfully",
		"data":    BookModels,
	})
	return nil
}

func (r *Repository) getBookById(context *fiber.Ctx) error {
	return context.SendString("getBookById")
}

func (r *Repository) deleteBook(context *fiber.Ctx) error {
	return context.SendString("deleteBook")
}

func (r *Repository) setupRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Get("/books", r.getBooks)
	api.Get("/books/:id", r.getBookById)
	api.Post("/books", r.createBook)
	api.Delete("/books/:id", r.deleteBook)
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := storage.NewConnection(config)
	if err != nil {
		log.Fatal("Error connecting to database")
	}

	r := Repository{
		DB: db,
	}
	// Create a new Fiber app instance
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	r.setupRoutes(app)

	port := ":8081"
	if err := app.Listen(port); err != nil {
		log.Fatal(err)
	} else {
		log.Println("Server started on http://localhost:" + port)
	}
}
