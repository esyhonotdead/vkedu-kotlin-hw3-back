package httpapi

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"vasko.vkedu.hw3.back/internal/routes"
)

type Store interface {
	FindRoutes(context.Context, routes.Filter) ([]routes.Route, error)
	ListFilters(context.Context) ([]routes.Tag, error)
}

type routeHandlers struct {
	store Store
}

func NewRouter(store Store) *http.ServeMux {
	handlers := routeHandlers{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/assets/{file}", routeImage)
	mux.HandleFunc("GET /api/v1/routes", handlers.listRoutes)
	mux.HandleFunc("GET /api/v1/routes/city", handlers.routesByCity)
	mux.HandleFunc("GET /api/v1/routes/search", handlers.searchRoutes)
	mux.HandleFunc("GET /api/v1/filters", func(w http.ResponseWriter, r *http.Request) {
		filters, err := store.ListFilters(r.Context())
		writeResult(w, filters, err)
	})
	return mux
}

func writeResult(w http.ResponseWriter, result any, err error) {
	if err != nil {
		log.Printf("Read catalog: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "catalog unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("Write JSON response: %v", err)
	}
}
