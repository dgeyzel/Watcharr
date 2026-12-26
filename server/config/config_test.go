package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Config files from upstream Watcharr may still contain keys this fork
// removed. They must load without error and be ignored.
func TestOldConfigWithRemovedKeysLoads(t *testing.T) {
	old := DataPath
	DataPath = t.TempDir()
	t.Cleanup(func() { DataPath = old })

	oldCfg := `{
	"JWT_SECRET": "keep-me",
	"DEFAULT_COUNTRY": "GB",
	"JELLYFIN_HOST": "http://jellyfin:8096",
	"USE_EMBY": true,
	"SIGNUP_ENABLED": true,
	"TMDB_KEY": "abc",
	"PLEX_HOST": "http://plex:32400",
	"PLEX_MACHINE_ID": "machine",
	"HEADER_AUTH": {"enabled": true, "headerName": "Remote-User", "autoLogin": true, "logoutUrl": "https://x"},
	"SONARR": [{"name": "s", "host": "http://sonarr", "key": "k", "qualityProfile": 1, "rootFolder": 1, "languageProfile": 1, "automaticSearch": true}],
	"RADARR": [{"name": "r", "host": "http://radarr", "key": "k", "qualityProfile": 1, "rootFolder": 1, "automaticSearch": true}],
	"TWITCH": {"clientId": "id", "clientSecret": "secret"},
	"DEBUG": true
}`
	if err := os.WriteFile(filepath.Join(DataPath, "watcharr.json"), []byte(oldCfg), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Get()
	if err != nil {
		t.Fatalf("old config failed to load: %v", err)
	}
	if cfg.JWT_SECRET != "keep-me" || cfg.DEFAULT_COUNTRY != "GB" || cfg.TMDB_KEY != "abc" || !cfg.DEBUG {
		t.Fatalf("kept keys not read correctly: %+v", cfg)
	}

	// Writing drops the removed keys.
	if err := cfg.Write(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(DataPath, "watcharr.json"))
	for _, k := range []string{"JELLYFIN_HOST", "SIGNUP_ENABLED", "PLEX_HOST", "HEADER_AUTH", "SONARR", "RADARR", "USE_EMBY", "TWITCH"} {
		if strings.Contains(string(b), k) {
			t.Fatalf("removed key %s written back to config: %s", k, b)
		}
	}
}

func TestRemovedKeysCannotBeUpdated(t *testing.T) {
	c := &ServerConfig{}
	for _, k := range []string{"JELLYFIN_HOST", "USE_EMBY", "SIGNUP_ENABLED", "PLEX_HOST"} {
		if err := c.UpdateConfig(k, "x"); err == nil {
			t.Fatalf("expected UpdateConfig(%s) to fail", k)
		}
	}
}

// A hand-edited config with a JSON mistake must say which file and which
// line, not just "invalid character".
func TestBrokenConfigNamesFileAndLine(t *testing.T) {
	old := DataPath
	DataPath = t.TempDir()
	t.Cleanup(func() { DataPath = old })

	broken := `{
	"JWT_SECRET": "keep-me",
	"DEFAULT_COUNTRY": "US"
	"SIGNUP_ENABLED": true
}`
	if err := os.WriteFile(filepath.Join(DataPath, "watcharr.json"), []byte(broken), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Get()
	if err == nil {
		t.Fatal("broken config loaded without error")
	}
	msg := err.Error()
	for _, want := range []string{"watcharr.json", "not valid JSON", "line 4", "comma"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error %q does not mention %q", msg, want)
		}
	}
}

func writeConfig(t *testing.T, body string) {
	t.Helper()
	old := DataPath
	DataPath = t.TempDir()
	t.Cleanup(func() { DataPath = old })
	if err := os.WriteFile(filepath.Join(DataPath, "watcharr.json"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

// Environment variables override the file, and are never written back to it.
func TestEnvOverridesConfigAndIsNeverWritten(t *testing.T) {
	writeConfig(t, `{"JWT_SECRET": "file-secret", "TMDB_KEY": "file-key", "DEFAULT_COUNTRY": "GB"}`)
	envSecret := "an-environment-secret-that-is-long-enough"
	t.Setenv("JWT_SECRET", envSecret)
	t.Setenv("TMDB_KEY", "env-key")
	t.Setenv("TRUSTED_PROXIES", " 10.0.0.0/8 , 100.64.0.0/10 ")
	t.Setenv("DEBUG", "true")

	cfg, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWT_SECRET != envSecret || cfg.TMDB_KEY != "env-key" || !cfg.DEBUG {
		t.Fatalf("env not applied: %+v", cfg)
	}
	if len(cfg.TRUSTED_PROXIES) != 2 || cfg.TRUSTED_PROXIES[0] != "10.0.0.0/8" || cfg.TRUSTED_PROXIES[1] != "100.64.0.0/10" {
		t.Fatalf("TRUSTED_PROXIES = %q", cfg.TRUSTED_PROXIES)
	}
	if cfg.DEFAULT_COUNTRY != "GB" {
		t.Fatalf("file value lost: %q", cfg.DEFAULT_COUNTRY)
	}

	// Changing a file setting writes the file, without the env values.
	if err := cfg.UpdateConfig("DEFAULT_COUNTRY", "FR"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(DataPath, "watcharr.json"))
	for _, leaked := range []string{envSecret, "env-key", "10.0.0.0/8"} {
		if strings.Contains(string(b), leaked) {
			t.Fatalf("env value %q written to config: %s", leaked, b)
		}
	}
	if !strings.Contains(string(b), "file-secret") || !strings.Contains(string(b), `"FR"`) {
		t.Fatalf("file values not kept: %s", b)
	}
	if fi, _ := os.Stat(filepath.Join(DataPath, "watcharr.json")); fi.Mode().Perm()&0077 != 0 {
		t.Fatalf("config readable by others: %v", fi.Mode().Perm())
	}

	// A setting from the environment can't be changed in the app.
	if err := cfg.UpdateConfig("TMDB_KEY", "ui-key"); err == nil {
		t.Fatal("changed an env setting from the app")
	}
}

func TestEnvRejectsShortJWTSecretAndBadDebug(t *testing.T) {
	writeConfig(t, `{"JWT_SECRET": "file-secret"}`)
	t.Setenv("JWT_SECRET", "too-short")
	if _, err := Get(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("short env JWT_SECRET: %v", err)
	}
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DEBUG", "yes please")
	if _, err := Get(); err == nil || !strings.Contains(err.Error(), "DEBUG") {
		t.Fatalf("bad DEBUG: %v", err)
	}
}

// Older versions created watcharr.json as 0755. Reading or writing it makes
// it owner only (os.WriteFile alone keeps an existing file's mode).
func TestExistingConfigIsMadePrivate(t *testing.T) {
	writeConfig(t, `{"JWT_SECRET": "file-secret"}`)
	p := filepath.Join(DataPath, "watcharr.json")
	perm := func() os.FileMode {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		return fi.Mode().Perm()
	}

	if err := os.Chmod(p, 0755); err != nil {
		t.Fatal(err)
	}
	cfg, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if perm()&0077 != 0 {
		t.Fatalf("after read: mode %v, want owner only", perm())
	}

	if err := os.Chmod(p, 0755); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Write(); err != nil {
		t.Fatal(err)
	}
	if perm()&0077 != 0 {
		t.Fatalf("after write: mode %v, want owner only", perm())
	}
}
