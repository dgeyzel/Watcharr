package main

import (
	"slices"
	"strings"

	"github.com/sbondCo/Watcharr/config"
)

// uiEnv is the environment for the SvelteKit UI server. It drops the server's
// secrets (the UI never needs them) and the PORT/HOST a host like Railway sets
// for the Go server, then pins the UI to 127.0.0.1:3000: only the Go server
// proxies to it, and only the Go server's port is public.
func uiEnv(env []string) []string {
	drop := append([]string{"PORT", "HOST"}, config.EnvKeys...)
	out := []string{}
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if slices.Contains(drop, k) {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "PORT=3000", "HOST=127.0.0.1")
}
