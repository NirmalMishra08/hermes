package routes

import (
	"hermes/internal/badger"
	"hermes/internal/config"
	"hermes/internal/handler"
	"hermes/internal/utils"
	"net/http"
	"sync"

	"github.com/go-chi/chi"
)

type Router struct {
	config *config.Config
	mux    *chi.Mux
	idx    utils.Index
	mu     *sync.RWMutex
	store     *badger.Store
}

func New(cfg *config.Config, store *badger.Store) *Router {
	r := chi.NewRouter()

	// add middlewares

	return &Router{
		config: cfg,
		mux:    r,
		store: store,
	}
}

func (r *Router) SetupRoutes() {
	handler := handler.NewIndexHandler(r.store)
	r.mux.Post("/add", handler.AddDocsHandler)
	r.mux.Get("/search", handler.SearchQuery)
}

func (r *Router) Handler() http.Handler {
	return r.mux
}
