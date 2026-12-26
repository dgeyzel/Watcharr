package app_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/feature/auth"
	"github.com/sbondCo/Watcharr/internal/testutil/testserver"
)

func adminUser(t *testing.T, s *testserver.Server) entity.User {
	t.Helper()
	var u entity.User
	if err := s.DB.Where("username = ?", testserver.AdminUsername).Take(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func signWith(t *testing.T, s *testserver.Server, claims entity.TokenClaims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.Cfg.JWT_SECRET))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// Tokens the server issues carry an expiry, and expired ones are refused.
func TestTokensExpire(t *testing.T) {
	s := testserver.New(t)
	token := s.SeedAdmin()

	claims := &entity.TokenClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(token, claims); err != nil {
		t.Fatal(err)
	}
	if claims.ExpiresAt == nil {
		t.Fatal("issued token has no expiry")
	}
	if d := time.Until(claims.ExpiresAt.Time); d < auth.TokenLifetime-time.Minute || d > auth.TokenLifetime {
		t.Fatalf("expiry %v from now, want about %v", d, auth.TokenLifetime)
	}

	u := adminUser(t, s)
	expired := signWith(t, s, entity.TokenClaims{
		UserID: u.ID, Username: u.Username, Version: u.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	})
	if rec := s.Do(http.MethodGet, "/api/watched", nil, expired); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired token: got %d, want 401", rec.Code)
	}

	// Tokens from before sign-ins expired have no expiry at all.
	noExpiry := signWith(t, s, entity.TokenClaims{
		UserID: u.ID, Username: u.Username, Version: u.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(time.Now())},
	})
	if rec := s.Do(http.MethodGet, "/api/watched", nil, noExpiry); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token without expiry: got %d, want 401", rec.Code)
	}
}

// Changing the password signs out every other token, but returns a new one
// for the browser that made the change.
func TestChangePasswordSignsOutOtherTokens(t *testing.T) {
	s := testserver.New(t)
	browserA := s.SeedAdmin()
	browserB := s.SignToken(adminUser(t, s))
	for _, tok := range []string{browserA, browserB} {
		if rec := s.Do(http.MethodGet, "/api/watched", nil, tok); rec.Code != http.StatusOK {
			t.Fatalf("before change: got %d", rec.Code)
		}
	}

	rec := s.Do(http.MethodPost, "/api/auth/change_password", map[string]string{
		"oldPassword": testserver.AdminPassword,
		"newPassword": "a-brand-new-long-password",
	}, browserA)
	if rec.Code != http.StatusOK {
		t.Fatalf("change_password: got %d: %s", rec.Code, rec.Body.String())
	}
	fresh := testserver.DecodeJSON[struct {
		Token string `json:"token"`
	}](t, rec).Token
	if fresh == "" {
		t.Fatal("change_password returned no new token")
	}

	for name, tok := range map[string]string{"changing browser's old token": browserA, "other browser": browserB} {
		if rec := s.Do(http.MethodGet, "/api/watched", nil, tok); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s after change: got %d, want 401", name, rec.Code)
		}
	}
	if rec := s.Do(http.MethodGet, "/api/watched", nil, fresh); rec.Code != http.StatusOK {
		t.Fatalf("new token: got %d, want 200", rec.Code)
	}
	// A visitor route still works with a stale token in the header.
	if rec := s.Do(http.MethodGet, "/api/public/stats", nil, browserB); rec.Code != http.StatusOK {
		t.Fatalf("public route with stale token: got %d", rec.Code)
	}
}

// A password reset from the command line signs out every token.
func TestResetPasswordSignsOutAllTokens(t *testing.T) {
	s := testserver.New(t)
	token := s.SeedAdmin()
	svc := auth.NewService(s.DB, s.Cfg)
	if _, err := svc.ResetAdminPassword("", "a-brand-new-long-password"); err != nil {
		t.Fatal(err)
	}
	if rec := s.Do(http.MethodGet, "/api/watched", nil, token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token after reset: got %d, want 401", rec.Code)
	}
	if rec := s.Do(http.MethodPost, "/api/auth/", map[string]string{
		"username": testserver.AdminUsername, "password": "a-brand-new-long-password",
	}, ""); rec.Code != http.StatusOK {
		t.Fatalf("login with reset password: got %d", rec.Code)
	}
}
