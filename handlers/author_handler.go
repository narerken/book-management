package handlers

import (
	"bookmanagement/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthorHandlerInterface interface {
	GetAllAuthors(c *gin.Context)
	CreateAuthor(c *gin.Context)
}

type AuthorHandler struct {
	Authors map[int]models.Author
}

func (authorH *AuthorHandler) GetAllAuthors(c *gin.Context) {
	var authors []models.Author
	for _, author := range authorH.Authors {
		authors = append(authors, author)
	}

	c.JSON(http.StatusOK, authors)
}

func (authorH *AuthorHandler) CreateAuthor(c *gin.Context) {
	var author models.Author
	if err := c.ShouldBindJSON(&author); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if author.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	authorH.Authors[author.ID] = author

	c.JSON(http.StatusCreated, author)
}
