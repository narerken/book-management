package handlers

import (
	"bookmanagement/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryHandlerInterface interface {
	GetAllCategories(c *gin.Context)
	CreateCategory(c *gin.Context)
}

type CategoryHandler struct {
	Categories map[int]models.Category
}

func (catH *CategoryHandler) GetAllCategories(c *gin.Context) {
	var categories []models.Category
	for _, category := range catH.Categories {
		categories = append(categories, category)
	}

	c.JSON(http.StatusOK, categories)
}

func (catH *CategoryHandler) CreateCategory(c *gin.Context) {
	var category models.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if category.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	catH.Categories[category.ID] = category

	c.JSON(http.StatusCreated, category)
}
