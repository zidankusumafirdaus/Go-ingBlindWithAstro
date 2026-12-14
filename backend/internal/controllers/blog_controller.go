package controllers

import (
	"net/http"

	"Go-ingBlindWithAstro/internal/helpers"
	"Go-ingBlindWithAstro/internal/services"
	"Go-ingBlindWithAstro/internal/validators"
)

type PostController struct {
	svc *services.PostService
}

func NewPostController(svc *services.PostService) *PostController {
	return &PostController{svc: svc}
}

func (c *PostController) List(w http.ResponseWriter, r *http.Request) {
	list := c.svc.List()
	for i := range list {
		list[i].CoverImage = helpers.FirstImage(list[i].Content)
		list[i].Content = ""
	}
	helpers.WriteJSON(w, list)
}

func (c *PostController) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := validators.PostID(id); err != nil {
		http.Error(w, "id tidak valid", http.StatusBadRequest)
		return
	}
	p, ok := c.svc.Get(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	helpers.WriteJSON(w, p)
}
