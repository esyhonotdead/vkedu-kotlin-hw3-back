package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"testing"

	"vasko.vkedu.hw3.back/data"
	"vasko.vkedu.hw3.back/internal/httpapi"
	"vasko.vkedu.hw3.back/internal/routes"
)

type testStore routes.Catalog

func (s testStore) FindRoutes(_ context.Context, f routes.Filter) ([]routes.Route, error) {
	return f.Apply(routes.Catalog(s)), nil
}

func (s testStore) ListFilters(context.Context) ([]routes.Tag, error) {
	return s.Filters, nil
}

func TestRouteEndpoints(t *testing.T) {
	router := httpapi.NewRouter(testStore{Routes: []routes.Route{
		{ID: 1, Name: "Лесная тропа", City: "Москва", TransportTypeID: 6, CategoryIDs: []int{2}},
		{ID: 2, Name: "Прогулка по центру", City: "Казань", TransportTypeID: 6, CategoryIDs: []int{1}},
	}, Filters: []routes.Tag{
		{ID: 1, Name: "История", Type: "theme"},
		{ID: 2, Name: "Природа", Type: "theme"},
		{ID: 6, Name: "Пешком", Type: "transport"},
	}})

	walking := url.QueryEscape(" ПЕШКОМ ")
	nature := url.QueryEscape("природа")
	trail := url.QueryEscape(" ТРОПА ")
	moscow := url.QueryEscape(" МОСКВА ")
	kazan := url.QueryEscape("Казань")
	tests := []struct {
		name         string
		path         string
		ids          []int
		errorMessage string
	}{
		{"all routes", "/api/v1/routes", []int{1, 2}, ""},
		{"partial name match", "/api/v1/routes/search?name=" + trail, []int{1}, ""},
		{"tag match", "/api/v1/routes/search?tag=" + walking, []int{1, 2}, ""},
		{"all tags must match", "/api/v1/routes/search?tag=" + walking + "&tag=" + nature, []int{1}, ""},
		{"name and tag must match", "/api/v1/routes/search?name=" + trail + "&tag=" + url.QueryEscape("история"), []int{}, ""},
		{"city only in search", "/api/v1/routes/search?city=" + moscow, []int{1}, ""},
		{"city, name and tag match", "/api/v1/routes/search?city=" + moscow + "&name=" + trail + "&tag=" + walking, []int{1}, ""},
		{"city differs despite matching name and tag", "/api/v1/routes/search?city=" + kazan + "&name=" + trail + "&tag=" + walking, []int{}, ""},
		{"routes by city", "/api/v1/routes/city?city=" + moscow, []int{1}, ""},
		{"city requires a full match", "/api/v1/routes/city?city=" + url.QueryEscape("Моск"), []int{}, ""},
		{"missing city", "/api/v1/routes/city?city=%20", nil, "city is required"},
		{"no matches", "/api/v1/routes/search?name=zzz", []int{}, ""},
		{"missing filters", "/api/v1/routes/search?tag=%20", nil, "name, tag or city is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			wantStatus := http.StatusOK
			if tt.errorMessage != "" {
				wantStatus = http.StatusBadRequest
			}
			if response.Code != wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, wantStatus)
			}
			if tt.errorMessage != "" {
				var body map[string]string
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body["error"] != tt.errorMessage {
					t.Fatalf("unexpected error response: %s", response.Body)
				}
				return
			}

			var matches []routes.Route
			if err := json.Unmarshal(response.Body.Bytes(), &matches); err != nil || matches == nil {
				t.Fatalf("expected a JSON array, got %s", response.Body)
			}
			var ids []int
			for _, route := range matches {
				ids = append(ids, route.ID)
			}
			if !slices.Equal(ids, tt.ids) {
				t.Errorf("route IDs = %v, want %v", ids, tt.ids)
			}
		})
	}
}

func TestStopCoordinates(t *testing.T) {
	router := httpapi.NewRouter(testStore{Routes: []routes.Route{{
		Name:  "Center",
		Stops: []routes.Stop{{Name: "Theater", Type: "start", Latitude: 55.7597, Longitude: 37.6188}},
	}}})

	for _, path := range []string{"/api/v1/routes", "/api/v1/routes/search?name=Center"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

			var routes []struct {
				Stops []map[string]any `json:"stops"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &routes); err != nil || len(routes) != 1 || len(routes[0].Stops) != 1 {
				t.Fatalf("expected one stop in response, got %s", response.Body)
			}
			stop := routes[0].Stops[0]
			if stop["latitude"] != 55.7597 || stop["longitude"] != 37.6188 {
				t.Errorf("stop coordinates are incorrect: %v", stop)
			}
		})
	}
}

func TestCatalogResponses(t *testing.T) {
	catalog, err := routes.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.NewRouter(testStore(catalog))
	for _, resource := range []string{"routes", "filters"} {
		t.Run(resource, func(t *testing.T) {
			source, err := data.Files.ReadFile(resource + ".json")
			if err != nil {
				t.Fatal(err)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/"+resource, nil))
			if resource == "routes" {
				source = bytes.ReplaceAll(source, []byte("/api/v1/assets/"), []byte("http://example.com/api/v1/assets/"))
			}
			var got, want any
			if err := json.Unmarshal(source, &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if response.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
				t.Errorf("response differs from data/%s.json", resource)
			}
		})
	}
}
