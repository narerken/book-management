package handlers

import (
	"bookmanagement/models"
	"encoding/json"
	"net/http"
)

type CategoryHandlerInterface interface {
	GetAllCategories(w http.ResponseWriter, r *http.Request)
	CreateCategory(w http.ResponseWriter, r *http.Request)
}

type CategoryHandler struct {
	Categories map[int]models.Category
}

func (catH *CategoryHandler) GetAllCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var categories []models.Category
	for _, category := range catH.Categories {
		categories = append(categories, category)
	}

	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(categories)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (catH *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var category models.Category
	err := json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if category.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	catH.Categories[category.ID] = category

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
