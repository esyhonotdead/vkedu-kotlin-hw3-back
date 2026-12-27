package httpapi

import (
	"net/http"
	"strings"

	"vasko.vkedu.hw3.back/internal/routes"
)

func (h routeHandlers) routesByCity(w http.ResponseWriter, r *http.Request) {
	city := strings.TrimSpace(r.URL.Query().Get("city"))
	if city == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "city is required"})
		return
	}
	filter := routes.Filter{City: city}
	matches, err := h.store.FindRoutes(r.Context(), filter)
	writeResult(w, matches, err)
}
