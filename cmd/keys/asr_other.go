//go:build !linux

package main

import "net/http"

func (a *app) enableASR(*http.Server, *http.ServeMux) {}
