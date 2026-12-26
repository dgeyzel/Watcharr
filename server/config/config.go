package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/sbondCo/Watcharr/logging"
	"github.com/sbondCo/Watcharr/util"
)

var DataPath = func() string {
	path := os.Getenv("WATCHARR_DATA")
	if path == "" {
		path = "./data"
	}
	return path
}()

// ServerConfig is read from `watcharr.json` in the data dir.
//
// Keys removed in this fork (JELLYFIN_HOST, USE_EMBY, SIGNUP_ENABLED,
// PLEX_HOST, PLEX_MACHINE_ID, HEADER_AUTH, SONARR, RADARR, TWITCH) may still exist
// in old config files, they are ignored when read and dropped on next write.
type ServerConfig struct {
	// Used to sign JWT tokens. Make sure to make
	// it strong, just like a very long, complicated password.
	JWT_SECRET string `json:",omitempty"`

	// Default country for new users. This is used to set the default
	// region to get correct content streaming providers.
	// TODO Enforce iso_3166_1 validity (same as tmdb)
	DEFAULT_COUNTRY string `json:",omitempty"`

	// Optional: Provide your own TMDB API Key.
	// If unprovided, the default Watcharr API key will be used.
	TMDB_KEY string `json:",omitempty"`

	// Optional: Override the TMDB API base url (default
	// https://api.themoviedb.org/3). Used to point tests at a stub server.
	// The TMDB_API_BASE env var takes precedence over this.
	TMDB_API_BASE string `json:",omitempty"`

	// Optional: Override the TMDB image base url (default
	// https://image.tmdb.org/t/p). The TMDB_IMAGE_BASE env var takes
	// precedence over this.
	TMDB_IMAGE_BASE string `json:",omitempty"`

	// Optional: IPs/CIDRs of reverse proxies in front of Watcharr. Only
	// these are trusted to set X-Forwarded-For, which is used as the client
	// ip for rate limiting. When empty, the direct connection ip is used.
	TRUSTED_PROXIES []string `json:",omitempty"`

	// Optional: Schedule for tasks.
	TASK_SCHEDULE map[string]int `json:",omitempty"`

	// Enable/disable debug logging. Useful for when trying
	// to figure out exactly what the server is doing at a point
	// of failure.
	// Set to `true` to enable.
	DEBUG bool `json:",omitempty"`

	// Keys set by an environment variable (see applyEnv), with the values
	// they had in watcharr.json, so Write never saves an env var's value
	// (often a secret) to the file.
	envKeys  map[string]bool
	fromFile *ServerConfig
}

// EnvKeys are the settings an environment variable of the same name
// overrides. On hosts like Railway these are set as service variables, so
// secrets never need to be written to the data volume.
var EnvKeys = []string{"JWT_SECRET", "TMDB_KEY", "TRUSTED_PROXIES", "DEFAULT_COUNTRY", "DEBUG"}

// applyEnv overrides settings from environment variables. An empty variable
// is ignored.
func (c *ServerConfig) applyEnv() error {
	c.fromFile = &ServerConfig{
		JWT_SECRET:      c.JWT_SECRET,
		TMDB_KEY:        c.TMDB_KEY,
		TRUSTED_PROXIES: c.TRUSTED_PROXIES,
		DEFAULT_COUNTRY: c.DEFAULT_COUNTRY,
		DEBUG:           c.DEBUG,
	}
	c.envKeys = map[string]bool{}
	for _, k := range EnvKeys {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		switch k {
		case "JWT_SECRET":
			c.JWT_SECRET = v
		case "TMDB_KEY":
			c.TMDB_KEY = v
		case "DEFAULT_COUNTRY":
			c.DEFAULT_COUNTRY = v
		case "TRUSTED_PROXIES":
			c.TRUSTED_PROXIES = nil
			for _, p := range strings.Split(v, ",") {
				if p = strings.TrimSpace(p); p != "" {
					c.TRUSTED_PROXIES = append(c.TRUSTED_PROXIES, p)
				}
			}
		case "DEBUG":
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("environment variable DEBUG must be true or false, got %q", v)
			}
			c.DEBUG = b
		}
		c.envKeys[k] = true
		slog.Info("Config: setting taken from environment variable", "key", k)
	}
	return nil
}

// FromEnv reports if setting k was set by an environment variable.
func (c *ServerConfig) FromEnv(k string) bool {
	return c.envKeys[k]
}

// ServerConfig, but with JWT_SECRET removed from json.
// Used for returning to user from get config api request.
//
// Technically only admins will have access to that api route,
// but I feel more comfortable removing it anyways (+ this is
// not editable on frontend, so not needed).
func (c *ServerConfig) GetSafe() ServerConfig {
	return ServerConfig{
		DEFAULT_COUNTRY: c.DEFAULT_COUNTRY,
		TMDB_KEY:        c.TMDB_KEY,
		DEBUG:           c.DEBUG,
	}
}

// TMDBAPIBase returns the configured TMDB API base url, preferring the
// TMDB_API_BASE env var. Empty means use the TMDB default.
func (c *ServerConfig) TMDBAPIBase() string {
	if v := os.Getenv("TMDB_API_BASE"); v != "" {
		return v
	}
	return c.TMDB_API_BASE
}

// TMDBImageBase returns the configured TMDB image base url, preferring the
// TMDB_IMAGE_BASE env var. Empty means use the TMDB default.
func (c *ServerConfig) TMDBImageBase() string {
	if v := os.Getenv("TMDB_IMAGE_BASE"); v != "" {
		return v
	}
	return c.TMDB_IMAGE_BASE
}

type ServerConfigGetByName struct {
	Value any `json:"value"`
}

// Get config item by name.
func (c *ServerConfig) Get(s string) (ServerConfigGetByName, error) {
	switch s {
	case "DEFAULT_COUNTRY":
		return ServerConfigGetByName{Value: c.DEFAULT_COUNTRY}, nil
	case "TMDB_KEY":
		return ServerConfigGetByName{Value: c.TMDB_KEY}, nil
	case "DEBUG":
		return ServerConfigGetByName{Value: c.DEBUG}, nil
	}
	return ServerConfigGetByName{}, errors.New("invalid setting")
}

// Update server config property
func (c *ServerConfig) UpdateConfig(k string, v any) error {
	slog.Debug("updateConfig", "k", k, "v", v)
	if v == nil {
		return errors.New("invalid value")
	}
	if c.FromEnv(k) {
		return fmt.Errorf("%s is set by an environment variable, change it there", k)
	}
	switch k {
	case "TMDB_KEY":
		s, ok := v.(string)
		if !ok {
			return errors.New("invalid value")
		}
		c.TMDB_KEY = s
	case "DEBUG":
		b, ok := v.(bool)
		if !ok {
			return errors.New("invalid value")
		}
		c.DEBUG = b
		logging.SetLevel(c.DEBUG)
	case "DEFAULT_COUNTRY":
		s, ok := v.(string)
		if !ok {
			return errors.New("invalid value")
		}
		c.DEFAULT_COUNTRY = s
	default:
		return errors.New("invalid setting")
	}
	err := c.Write()
	if err != nil {
		slog.Error("updateConfig: Failed to write updated config!", "error", err)
		return errors.New("failed to write config")
	}
	return nil
}

// Write current Config to file
// Settings that came from environment variables keep their file values.
func (c *ServerConfig) Write() error {
	out := *c
	if c.FromEnv("JWT_SECRET") {
		out.JWT_SECRET = c.fromFile.JWT_SECRET
	}
	if c.FromEnv("TMDB_KEY") {
		out.TMDB_KEY = c.fromFile.TMDB_KEY
	}
	if c.FromEnv("TRUSTED_PROXIES") {
		out.TRUSTED_PROXIES = c.fromFile.TRUSTED_PROXIES
	}
	if c.FromEnv("DEFAULT_COUNTRY") {
		out.DEFAULT_COUNTRY = c.fromFile.DEFAULT_COUNTRY
	}
	if c.FromEnv("DEBUG") {
		out.DEBUG = c.fromFile.DEBUG
	}
	barej, err := json.MarshalIndent(out, "", "\t")
	if err != nil {
		return err
	}
	return writeConfigFile(barej)
}

// writeConfigFile writes watcharr.json readable by its owner only: it holds
// the JWT secret. os.WriteFile only sets the mode on a new file, so the mode
// is also fixed on an existing one (older versions created it as 0755).
func writeConfigFile(b []byte) error {
	p := path.Join(DataPath, "watcharr.json")
	if err := os.WriteFile(p, b, 0600); err != nil {
		return err
	}
	return os.Chmod(p, 0600)
}

// restrictConfigFile makes an existing watcharr.json owner only, if an older
// version left it readable by others.
func restrictConfigFile(p string) {
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm()&0077 == 0 {
		return
	}
	if err := os.Chmod(p, 0600); err != nil {
		slog.Warn("watcharr.json is readable by other users and could not be made private", "path", p, "error", err)
		return
	}
	slog.Info("Made watcharr.json readable by its owner only", "path", p)
}

// Read config file
// Calls generateConfig if file doesn't exist
func read() (*ServerConfig, error) {
	cfgPath := path.Join(DataPath, "watcharr.json")
	b, err := os.ReadFile(cfgPath)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Info("Config file doesn't exist... generating.")
			if genCfg, err := generateConfig(); err == nil {
				return genCfg, nil
			}
		}
		return nil, err
	}
	restrictConfigFile(cfgPath)

	c := new(ServerConfig)
	// Unknown (e.g. removed) keys are ignored.
	if err = json.Unmarshal(b, c); err != nil {
		return nil, configError(cfgPath, b, err)
	}
	return c, nil
}

// configError explains a config file that can't be parsed: which file, and
// for a JSON syntax mistake the line it is on, so it can be fixed by hand.
func configError(cfgPath string, b []byte, err error) error {
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		line := 1 + strings.Count(string(b[:min(int(syn.Offset), len(b))]), "\n")
		return fmt.Errorf("%s is not valid JSON (line %d: %v). Check for a missing or extra comma", cfgPath, line, err)
	}
	var typ *json.UnmarshalTypeError
	if errors.As(err, &typ) {
		return fmt.Errorf("%s: %q has the wrong type of value (%v)", cfgPath, typ.Field, err)
	}
	return fmt.Errorf("%s could not be read: %w", cfgPath, err)
}

// Ensure required config is provided
func initFromConfig(c *ServerConfig) {
	if c.JWT_SECRET == "" {
		log.Fatal("JWT_SECRET missing from config!")
	}
}

// Generate new barebones watcharr.json config file.
// Generates a JWT_SECRET and set default config.
func generateConfig() (*ServerConfig, error) {
	key, err := util.GenerateString(64)
	if err != nil {
		return nil, err
	}
	cfg := ServerConfig{
		JWT_SECRET: key,
		// Other defaults..
		DEFAULT_COUNTRY: "US",
	}
	barej, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return nil, err
	}
	return &cfg, writeConfigFile(barej)
}

// MinJWTSecretLength is the shortest JWT_SECRET accepted from an environment
// variable (the generated one is 64 characters). Anyone who knows the secret
// can sign in as the admin.
const MinJWTSecretLength = 32

// Get server config.
// Reads from config file, then applies environment variable overrides.
func Get() (*ServerConfig, error) {
	cfg, err := read()
	if err != nil {
		return nil, err
	}
	if err := cfg.applyEnv(); err != nil {
		return nil, err
	}
	initFromConfig(cfg)
	if cfg.FromEnv("JWT_SECRET") && len(cfg.JWT_SECRET) < MinJWTSecretLength {
		return nil, fmt.Errorf("environment variable JWT_SECRET must be at least %d characters", MinJWTSecretLength)
	}
	return cfg, nil
}
