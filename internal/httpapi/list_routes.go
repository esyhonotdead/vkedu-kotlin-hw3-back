package httpapi

import "net/http"

func (h routeHandlers) listRoutes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.routes)
}
