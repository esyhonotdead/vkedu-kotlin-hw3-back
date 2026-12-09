package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"vasko.vkedu.hw3.back/internal/routes"
)

type routeHandlers struct {
	routes []routes.Route
}

func NewRouter(catalog []routes.Route) *http.ServeMux {
	handlers := routeHandlers{routes: catalog}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/routes", handlers.listRoutes)
	mux.HandleFunc("GET /api/v1/routes/city", handlers.routesByCity)
	mux.HandleFunc("GET /api/v1/routes/search", handlers.searchRoutes)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("Write JSON response: %v", err)
	}
}
