package main

import "embed"

//go:embed all:web
var embeddedWebFS embed.FS
