package handlers

import (
	"bookmanagement/models"
	"encoding/json"
	"net/http"
)

type AuthorHandlerInterface interface {
	GetAllAuthors(w http.ResponseWriter, r *http.Request)
	CreateAuthor(w http.ResponseWriter, r *http.Request)
}

type AuthorHandler struct {
	Authors map[int]models.Author
}

func (authorH *AuthorHandler) GetAllAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var authors []models.Author
	for _, author := range authorH.Authors {
		authors = append(authors, author)
	}

	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(authors)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (authorH *AuthorHandler) CreateAuthor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var author models.Author
	err := json.NewDecoder(r.Body).Decode(&author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if author.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	authorH.Authors[author.ID] = author

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
