package routes

import (
	_ "embed"
	"encoding/json"
)

//go:embed routes.json
var routeData []byte

func LoadCatalog() ([]Route, error) {
	var routes []Route
	if err := json.Unmarshal(routeData, &routes); err != nil {
		return nil, err
	}
	for i := range routes {
		routes[i].Metrics.StopCount = len(routes[i].Stops)
	}
	return routes, nil
}
