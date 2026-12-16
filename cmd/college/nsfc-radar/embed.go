package main

import "embed"

//go:embed all:web
var embeddedWebFS embed.FS

//go:embed seed/seed_data.json.gz
var embeddedSeedGZ []byte
