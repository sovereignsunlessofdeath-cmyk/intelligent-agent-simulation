package web

import "embed"

// Assets contains the browser dashboard served by the HTTP API.
//
//go:embed index.html
var Assets embed.FS
