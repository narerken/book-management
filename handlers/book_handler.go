package handlers

import (
	"bookmanagement/models"
	"encoding/json"
	"net/http"
	"strconv"
)

type BookHandlerInterface interface {
	GetAllBooks(w http.ResponseWriter, r *http.Request)
	CreateBook(w http.ResponseWriter, r *http.Request)
	GetBookById(w http.ResponseWriter, r *http.Request)
	UpdateBook(w http.ResponseWriter, r *http.Request)
	DeleteBook(w http.ResponseWriter, r *http.Request)
}

type BookHandler struct {
	Books      map[int]models.Book
	Authors    map[int]models.Author
	Categories map[int]models.Category
}

const maxPrice = 100

func (bookH *BookHandler) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var books []models.Book
	for _, book := range bookH.Books {
		books = append(books, book)
	}

	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(books)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (bookH *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var book models.Book
	err := json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if book.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	if book.AuthorID == 0 {
		http.Error(w, "author id is required", http.StatusBadRequest)
		return
	}

	if book.CategoryID == 0 {
		http.Error(w, "category id is required", http.StatusBadRequest)
		return
	}

	if book.Price <= 0 {
		http.Error(w, "price must be greater than zero", http.StatusBadRequest)
		return
	}

	if book.Price > maxPrice {
		http.Error(w, "price is too large ", http.StatusBadRequest)
		return
	}

	_, ok := bookH.Authors[book.AuthorID]
	if !ok {
		http.Error(w, "author not found", http.StatusBadRequest)
		return
	}

	_, ok = bookH.Categories[book.CategoryID]
	if !ok {
		http.Error(w, "category not found", http.StatusBadRequest)
		return
	}

	bookH.Books[book.ID] = book

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (bookH *BookHandler) GetBookById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	book, ok := bookH.Books[id]
	if !ok {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (bookH *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	book, ok := bookH.Books[id]
	if !ok {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}

	var update models.Book
	err = json.NewDecoder(r.Body).Decode(&update)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if update.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	if update.AuthorID == 0 {
		http.Error(w, "author id is required", http.StatusBadRequest)
		return
	}
	if update.CategoryID == 0 {
		http.Error(w, "category id is required", http.StatusBadRequest)
		return
	}

	_, ok = bookH.Authors[update.AuthorID]
	if !ok {
		http.Error(w, "author not found", http.StatusBadRequest)
		return
	}

	_, ok = bookH.Categories[update.CategoryID]
	if !ok {
		http.Error(w, "category not found", http.StatusBadRequest)
		return
	}

	if update.Price <= 0 {
		http.Error(w, "price must be greater than zero", http.StatusBadRequest)
		return
	}
	if update.Price > maxPrice {
		http.Error(w, "price is too large", http.StatusBadRequest)
		return
	}

	update.ID = book.ID
	bookH.Books[id] = update

	err = json.NewEncoder(w).Encode(update)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (bookH *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, ok := bookH.Books[id]
	if !ok {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}

	delete(bookH.Books, id)

	w.WriteHeader(http.StatusNoContent)
}
