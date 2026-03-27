package main

import (
	"bookmanagement/handlers"
	"bookmanagement/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	authors := map[int]models.Author{
		1: {ID: 1, Name: "George Orwell"},
		2: {ID: 2, Name: "J.K. Rowling"},
		3: {ID: 3, Name: "Haruki Murakami"},
	}

	categories := map[int]models.Category{
		1: {ID: 1, Name: "Dystopian"},
		2: {ID: 2, Name: "Fantasy"},
		3: {ID: 3, Name: "Fiction"},
	}

	books := map[int]models.Book{
		1: {
			ID:         1,
			Title:      "1984",
			AuthorID:   1, // George Orwell
			CategoryID: 1, // Dystopian
			Price:      15.99,
		},
		2: {
			ID:         2,
			Title:      "Harry Potter and the Sorcerer's Stone",
			AuthorID:   2, // J.K. Rowling
			CategoryID: 2, // Fantasy
			Price:      20.50,
		},
		3: {
			ID:         3,
			Title:      "Kafka on the Shore",
			AuthorID:   3, // Haruki Murakami
			CategoryID: 3, // Fiction
			Price:      18.75,
		},
	}

	bookH := handlers.BookHandler{
		Books:      books,
		Authors:    authors,
		Categories: categories,
	}
	authorH := handlers.AuthorHandler{Authors: authors}
	categoryH := handlers.CategoryHandler{Categories: categories}

	r := gin.Default()

	r.GET("/books", bookH.GetAllBooks)
	r.POST("/books/create", bookH.CreateBook)
	r.GET("/books/:id", bookH.GetBookById)
	r.PUT("/books/update/:id", bookH.UpdateBook)
	r.DELETE("/books/delete/:id", bookH.DeleteBook)

	r.GET("/authors", authorH.GetAllAuthors)
	r.POST("/authors/create", authorH.CreateAuthor)

	r.GET("/categories", categoryH.GetAllCategories)
	r.POST("/categories/create", categoryH.CreateCategory)

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	log.Fatal(server.ListenAndServe())
}
