package data

import "embed"

//go:embed routes.json filters.json
var Files embed.FS
