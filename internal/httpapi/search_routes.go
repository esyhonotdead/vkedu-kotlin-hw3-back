package httpapi

import (
	"net/http"
	"strings"

	"vasko.vkedu.hw3.back/internal/routes"
)

func (h routeHandlers) searchRoutes(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := routes.Filter{
		Name: strings.TrimSpace(query.Get("name")),
		City: strings.TrimSpace(query.Get("city")),
	}
	for _, tag := range query["tag"] {
		if tag = strings.TrimSpace(tag); tag != "" {
			filter.Tags = append(filter.Tags, tag)
		}
	}
	if filter.Name == "" && filter.City == "" && len(filter.Tags) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name, tag or city is required"})
		return
	}
	matches, err := h.store.FindRoutes(r.Context(), filter)
	writeResult(w, matches, err)
}
