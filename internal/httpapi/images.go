package httpapi

import (
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"vasko.vkedu.hw3.back/data"
	"vasko.vkedu.hw3.back/internal/routes"
)

func routeImage(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if !strings.HasPrefix(file, "route_") || !strings.HasSuffix(file, ".jpg") || strings.Contains(file, "/") {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, data.Files, "assets/"+file)
}

func routeImageURL(r *http.Request, route routes.Route) string {
	path := route.ImageURL
	// Older MongoDB catalogs still contain the original placeholder URLs.
	if strings.HasPrefix(path, "https://example.com/") {
		file := fmt.Sprintf("assets/route_%d.jpg", route.ID)
		if _, err := fs.Stat(data.Files, file); err == nil {
			path = "/api/v1/" + file
		}
	}
	if !strings.HasPrefix(path, "/api/v1/assets/") {
		return path
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + path
}
