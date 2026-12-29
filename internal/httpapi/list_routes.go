package httpapi

import (
	"net/http"
	"slices"

	"vasko.vkedu.hw3.back/internal/routes"
)

func (h routeHandlers) listRoutes(w http.ResponseWriter, r *http.Request) {
	h.respondRoutes(w, r, routes.Filter{})
}

func (h routeHandlers) respondRoutes(w http.ResponseWriter, r *http.Request, filter routes.Filter) {
	matches, err := h.store.FindRoutes(r.Context(), filter)
	result := slices.Clone(matches)
	for i := range result {
		result[i].ImageURL = routeImageURL(r, result[i])
	}
	writeResult(w, result, err)
}
