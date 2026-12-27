package routes

import (
	"slices"
	"strings"
)

type Route struct {
	ID              int          `json:"id" bson:"_id"`
	Name            string       `json:"name" bson:"name"`
	City            string       `json:"city" bson:"city"`
	Description     string       `json:"description" bson:"description"`
	ImageURL        string       `json:"imageUrl" bson:"imageUrl"`
	CategoryIDs     []int        `json:"categoryIds" bson:"categoryIds"`
	TransportTypeID int          `json:"transportTypeId" bson:"transportTypeId"`
	Highlights      []string     `json:"highlights" bson:"highlights"`
	Metrics         RouteMetrics `json:"metrics" bson:"metrics"`
	Stops           []Stop       `json:"stops" bson:"stops"`
}

type RouteMetrics struct {
	DurationMinutes int `json:"durationMinutes" bson:"durationMinutes"`
	DistanceMeters  int `json:"distanceMeters" bson:"distanceMeters"`
}

type Stop struct {
	ID          int     `json:"id" bson:"id"`
	Description string  `json:"description" bson:"description"`
	ImageURL    string  `json:"imageUrl" bson:"imageUrl"`
	Name        string  `json:"name" bson:"name"`
	Type        string  `json:"type" bson:"type"`
	Latitude    float64 `json:"latitude" bson:"latitude"`
	Longitude   float64 `json:"longitude" bson:"longitude"`
}

type Filter struct {
	Name string
	City string
	Tags []string
}

func (f Filter) Apply(catalog Catalog) []Route {
	name := strings.ToLower(f.Name)
	matches := make([]Route, 0)
	for _, route := range catalog.Routes {
		if f.City != "" && !strings.EqualFold(route.City, f.City) {
			continue
		}
		if strings.Contains(strings.ToLower(route.Name), name) && route.hasAllTags(catalog.Filters, f.Tags) {
			matches = append(matches, route)
		}
	}
	return matches
}

func (r Route) hasAllTags(filters []Tag, names []string) bool {
	for _, name := range names {
		if !slices.ContainsFunc(filters, func(tag Tag) bool {
			return strings.EqualFold(tag.Name, name) &&
				(tag.ID == r.TransportTypeID || slices.Contains(r.CategoryIDs, tag.ID))
		}) {
			return false
		}
	}
	return true
}
