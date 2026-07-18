package routes

import (
	"hermes/internal/config"
	"hermes/internal/handler"
	"hermes/internal/utils"
	"net/http"
	"sync"

	"github.com/dgraph-io/badger/v4"
	"github.com/go-chi/chi"
)

type Router struct {
	config *config.Config
	mux    *chi.Mux
	idx    utils.Index
	mu     *sync.RWMutex
	DB     *badger.DB
}

func New(cfg *config.Config, badgerDB *badger.DB) *Router {
	r := chi.NewRouter()

	// add middlewares

	return &Router{
		config: cfg,
		mux:    r,
		DB: badgerDB,
	}
}

func (r *Router) SetupRoutes() {
	handler := handler.NewIndexHandler()
	r.mux.Post("/add", handler.AddDocsHandler)
	r.mux.Get("/search", handler.SearchQuery)
}

func (r *Router) Handler() http.Handler {
	return r.mux
}
