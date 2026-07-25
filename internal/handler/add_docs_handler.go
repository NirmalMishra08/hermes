package handler

import (
	"encoding/json"
	"fmt"
	"hermes/internal/badger"
	"hermes/internal/model"
	"hermes/internal/utils"
	"net/http"
	"sync"
	"time"
)

type DocsHandler struct {
	idx utils.Index
	mu  sync.RWMutex
	db *badger.Store
}

func NewIndexHandler(store *badger.Store) *DocsHandler {
	return &DocsHandler{
		idx: make(utils.Index),
		db: store,
	}
}

func (h *DocsHandler) AddDocsHandler(w http.ResponseWriter, r *http.Request) {
	var Request []model.DocsRequest

	err := json.NewDecoder(r.Body).Decode(&Request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	start := time.Now()
	h.mu.Lock()
	
	h.db.Save()
	h.idx.Add(Request)
	h.mu.Unlock()
	fmt.Printf("time taken for adding: %v\n", time.Since(start))


	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")

}

func (h *DocsHandler) SearchQuery(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("q")
	if searchQuery == "" {
		http.Error(w, "missing query parameter 'q'", http.StatusBadRequest)
		return
	}

	start := time.Now()
	h.mu.RLock()
	matchedIDs := h.idx.Search(searchQuery)
	h.mu.RUnlock()

	fmt.Printf("time taken for searching: %v\n", time.Since(start))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(matchedIDs)

}
