package routes

import (
	"slices"
	"strings"
)

type Route struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	City        string       `json:"city"`
	Description string       `json:"description"`
	Tags        []string     `json:"tags"`
	Metrics     RouteMetrics `json:"metrics"`
	Stops       []Stop       `json:"stops"`
}

type RouteMetrics struct {
	StopCount       int `json:"stopCount"`
	DurationMinutes int `json:"durationMinutes"`
	DistanceMeters  int `json:"distanceMeters"`
}

type Stop struct {
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Filter struct {
	Name string
	City string
	Tags []string
}

func (f Filter) Apply(routes []Route) []Route {
	name := strings.ToLower(f.Name)
	matches := make([]Route, 0)
	for _, route := range routes {
		if f.City != "" && !strings.EqualFold(route.City, f.City) {
			continue
		}
		if strings.Contains(strings.ToLower(route.Name), name) && hasAllTags(route.Tags, f.Tags) {
			matches = append(matches, route)
		}
	}
	return matches
}

func hasAllTags(routeTags, filterTags []string) bool {
	for _, tag := range filterTags {
		if !slices.ContainsFunc(routeTags, func(candidate string) bool {
			return strings.EqualFold(candidate, tag)
		}) {
			return false
		}
	}
	return true
}
