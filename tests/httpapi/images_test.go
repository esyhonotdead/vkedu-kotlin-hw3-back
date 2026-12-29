package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"vasko.vkedu.hw3.back/data"
	"vasko.vkedu.hw3.back/internal/httpapi"
	"vasko.vkedu.hw3.back/internal/routes"
)

func TestRouteImages(t *testing.T) {
	catalog, err := routes.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.NewRouter(testStore(catalog))
	get := func(url string) *httptest.ResponseRecorder {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, url, nil))
		return res
	}
	const base = "http://10.0.2.2:8080"
	res := get(base + "/api/v1/routes")
	var items []routes.Route
	if err := json.Unmarshal(res.Body.Bytes(), &items); err != nil || len(items) != len(catalog.Routes) {
		t.Fatalf("unexpected routes: %s", res.Body)
	}
	for _, route := range items {
		file := fmt.Sprintf("assets/route_%d.jpg", route.ID)
		if route.ImageURL != base+"/api/v1/"+file {
			t.Fatalf("route %d: unexpected URL %s", route.ID, route.ImageURL)
		}
		want, err := data.Files.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		image := get(route.ImageURL)
		if image.Code != http.StatusOK || image.Header().Get("Content-Type") != "image/jpeg" || !bytes.Equal(image.Body.Bytes(), want) {
			t.Errorf("invalid image for route %d", route.ID)
		}
	}
	for _, file := range []string{"route_999.jpg", "routes.json", "..%2Ffilters.json"} {
		if res := get(base + "/api/v1/assets/" + file); res.Code != http.StatusNotFound {
			t.Errorf("%s: status %d", file, res.Code)
		}
	}
}

func TestExistingRouteImages(t *testing.T) {
	router := httpapi.NewRouter(testStore{Routes: []routes.Route{
		{ID: 1, ImageURL: "https://example.com/route.jpg"},
		{ID: 2, ImageURL: "https://cdn.example.org/photo.jpg"},
	}})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "https://api.example.org/api/v1/routes", nil))
	var items []routes.Route
	if err := json.Unmarshal(res.Body.Bytes(), &items); err != nil || len(items) != 2 ||
		items[0].ImageURL != "https://api.example.org/api/v1/assets/route_1.jpg" ||
		items[1].ImageURL != "https://cdn.example.org/photo.jpg" {
		t.Fatalf("unexpected image URLs: %s", res.Body)
	}
}
