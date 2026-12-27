package httpapi

import (
	"net/http"

	"vasko.vkedu.hw3.back/internal/routes"
)

func (h routeHandlers) listRoutes(w http.ResponseWriter, r *http.Request) {
	filter := routes.Filter{}
	matches, err := h.store.FindRoutes(r.Context(), filter)
	writeResult(w, matches, err)
}
