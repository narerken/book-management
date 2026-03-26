package main

import (
	"bookmanagement/handlers"
	"bookmanagement/models"
	"log"
	"net/http"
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

	mux := http.NewServeMux()

	mux.HandleFunc("GET /books", bookH.GetAllBooks)
	mux.HandleFunc("POST /books/create", bookH.CreateBook)
	mux.HandleFunc("GET /books/{id}", bookH.GetBookById)
	mux.HandleFunc("PUT /books/update/{id}", bookH.UpdateBook)
	mux.HandleFunc("DELETE /books/delete/{id}", bookH.DeleteBook)

	mux.HandleFunc("GET /authors", authorH.GetAllAuthors)
	mux.HandleFunc("POST /authors/create", authorH.CreateAuthor)

	mux.HandleFunc("GET /categories", categoryH.GetAllCategories)
	mux.HandleFunc("POST /categories/create", categoryH.CreateCategory)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}
