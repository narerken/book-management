package handlers

import (
	"bookmanagement/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type BookHandlerInterface interface {
	GetAllBooks(c *gin.Context)
	CreateBook(c *gin.Context)
	GetBookById(c *gin.Context)
	UpdateBook(c *gin.Context)
	DeleteBook(c *gin.Context)
}

type BookHandler struct {
	Books      map[int]models.Book
	Authors    map[int]models.Author
	Categories map[int]models.Category
}

const maxPrice = 100

func (bookH *BookHandler) GetAllBooks(c *gin.Context) {
	var books []models.Book
	for _, book := range bookH.Books {
		books = append(books, book)
	}

	c.JSON(http.StatusOK, books)
}

func (bookH *BookHandler) CreateBook(c *gin.Context) {
	var book models.Book
	err := c.BindJSON(&book)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if book.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	if book.AuthorID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author id is required"})
		return
	}

	if book.CategoryID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category id is required"})
		return
	}

	if book.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price must be greater than zero"})
		return
	}

	if book.Price > maxPrice {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price is too large"})
		return
	}

	if _, ok := bookH.Authors[book.AuthorID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author not found"})
		return
	}

	if _, ok := bookH.Categories[book.CategoryID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category not found"})
		return
	}

	bookH.Books[book.ID] = book

	c.JSON(http.StatusCreated, book)
}

func (bookH *BookHandler) GetBookById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book, ok := bookH.Books[id]
	if !ok {
		c.JSON(http.StatusOK, gin.H{"error": "book not found"})
		return
	}

	c.JSON(http.StatusOK, book)
}

func (bookH *BookHandler) UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	book, ok := bookH.Books[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	var update models.Book
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if update.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}
	if update.AuthorID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author id is required"})
		return
	}
	if update.CategoryID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category id is required"})
		return
	}
	if _, ok := bookH.Authors[update.AuthorID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author not found"})
		return
	}
	if _, ok := bookH.Categories[update.CategoryID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category not found"})
		return
	}
	if update.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price must be greater than zero"})
		return
	}
	if update.Price > maxPrice {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price is too large"})
		return
	}

	update.ID = book.ID
	bookH.Books[id] = update

	c.JSON(http.StatusOK, update)
}

func (bookH *BookHandler) DeleteBook(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	_, ok := bookH.Books[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	delete(bookH.Books, id)

	c.JSON(http.StatusNoContent, gin.H{"status": "no content"})
}
