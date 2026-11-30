package routes

import (
	"net/http"

	"Go-ingBlindWithAstro/internal/controllers"
)

func New(c *controllers.PostController) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/posts", c.List)
	mux.HandleFunc("GET /api/posts/{id}", c.Get)
	return mux
}
