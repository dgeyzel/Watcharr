package main

import (
	"slices"
	"testing"
)

func TestUIEnvDropsSecretsAndPinsPort(t *testing.T) {
	got := uiEnv([]string{
		"PATH=/usr/bin",
		"PORT=8080",
		"HOST=0.0.0.0",
		"JWT_SECRET=very-secret",
		"TMDB_KEY=key",
		"TRUSTED_PROXIES=10.0.0.0/8",
		"WATCHARR_DATA=/data",
	})
	want := []string{"PATH=/usr/bin", "WATCHARR_DATA=/data", "PORT=3000", "HOST=127.0.0.1"}
	if !slices.Equal(got, want) {
		t.Fatalf("uiEnv = %q, want %q", got, want)
	}
}
