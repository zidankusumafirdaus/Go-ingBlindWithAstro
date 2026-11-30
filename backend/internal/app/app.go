package app

import (
	"net/http"

	"Go-ingBlindWithAstro/internal/config"
	"Go-ingBlindWithAstro/internal/controllers"
	"Go-ingBlindWithAstro/internal/middlewares"
	"Go-ingBlindWithAstro/internal/routes"
	"Go-ingBlindWithAstro/internal/schedulers"
	"Go-ingBlindWithAstro/internal/services"
	"Go-ingBlindWithAstro/internal/store"
)

// New merangkai semua layer lalu mengembalikan handler siap pakai.
func New(cfg config.Config) (http.Handler, error) {
	st := store.New(cfg.DataFile)
	if err := st.Load(); err != nil {
		return nil, err
	}

	svc := services.NewPostService(st, cfg.FeedURL)
	ctrl := controllers.NewPostController(svc)

	var h http.Handler = routes.New(ctrl)
	h = middlewares.Logging(h)

	go schedulers.Run(cfg.Interval, svc)

	return h, nil
}
