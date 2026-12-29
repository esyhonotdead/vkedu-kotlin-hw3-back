package routes_test

import (
	"testing"

	"vasko.vkedu.hw3.back/internal/routes"
)

func TestLoadCatalog(t *testing.T) {
	catalog, err := routes.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Routes) == 0 {
		t.Fatal("embedded catalog is empty")
	}
	types := make(map[int]string)
	for _, tag := range catalog.Filters {
		if _, exists := types[tag.ID]; exists {
			t.Errorf("duplicate filter ID %d", tag.ID)
		}
		types[tag.ID] = tag.Type
	}
	stops := make(map[int]bool)
	for _, route := range catalog.Routes {
		if types[route.TransportTypeID] != "transport" {
			t.Errorf("route %d: invalid transport ID %d", route.ID, route.TransportTypeID)
		}
		for _, id := range route.CategoryIDs {
			if types[id] != "theme" {
				t.Errorf("route %d: invalid theme ID %d", route.ID, id)
			}
		}
		for _, stop := range route.Stops {
			if stop.ID <= 0 || stops[stop.ID] {
				t.Errorf("route %d: invalid or duplicate stop ID %d", route.ID, stop.ID)
			}
			stops[stop.ID] = true
		}
	}
}
