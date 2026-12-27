package routes

import (
	"encoding/json"
	"fmt"

	"vasko.vkedu.hw3.back/data"
)

type Tag struct {
	ID   int    `json:"id" bson:"_id"`
	Name string `json:"name" bson:"name"`
	Type string `json:"type" bson:"type"`
}

type Catalog struct {
	Routes  []Route
	Filters []Tag
}

func LoadCatalog() (Catalog, error) {
	var catalog Catalog
	if err := loadJSON("routes.json", &catalog.Routes); err != nil {
		return Catalog{}, err
	}
	if err := loadJSON("filters.json", &catalog.Filters); err != nil {
		return Catalog{}, err
	}
	return catalog, nil
}

func loadJSON(name string, target any) error {
	content, err := data.Files.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(content, target); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
