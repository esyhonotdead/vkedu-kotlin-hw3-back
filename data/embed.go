package data

import "embed"

//go:embed routes.json filters.json assets/route_*.jpg
var Files embed.FS
