package routes_test

import (
	"testing"

	"vasko.vkedu.hw3.back/internal/routes"
)

func TestLoadCatalog(t *testing.T) {
	catalog, err := routes.LoadCatalog()
	if err != nil {
		t.Fatalf("load embedded catalog: %v", err)
	}
	if len(catalog) == 0 {
		t.Fatal("embedded catalog is empty")
	}
	for _, route := range catalog {
		if route.Metrics.StopCount != len(route.Stops) {
			t.Errorf("route %d: stop count = %d, want %d", route.ID, route.Metrics.StopCount, len(route.Stops))
		}
	}
}
