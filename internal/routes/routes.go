package routes

import (
	"hermes/internal/config"
	"net/http"

	"github.com/go-chi/chi"
)

type Router struct {
	config *config.Config
	mux    *chi.Mux
}

func New(cfg *config.Config) *Router {
	r := chi.NewRouter()

	// add middlewares

	return &Router{
		config: cfg,
		mux:    r,
	}
}

func (r *Router) SetupRoutes() *chi.Mux {

}

func (r *Router) Handler() http.Handler {
	return r.mux
}
