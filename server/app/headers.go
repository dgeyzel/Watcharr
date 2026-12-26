package app

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// securityHeaders are set on every response: api responses and the UI pages
// proxied to the SvelteKit server. The page Content-Security-Policy comes
// from SvelteKit (kit.csp in svelte.config.js), which knows the hashes of
// its own inline scripts. /api/img sets its own stricter CSP.
var securityHeaderValues = map[string]string{
	// Only sent to browsers over https (Railway terminates TLS). No
	// includeSubDomains, so other subdomains of the owner's domain are not
	// forced onto https.
	"Strict-Transport-Security": "max-age=31536000",
	"X-Content-Type-Options":    "nosniff",
	// The site is never meant to be framed (clickjacking).
	"X-Frame-Options":    "DENY",
	"Referrer-Policy":    "strict-origin-when-cross-origin",
	"Permissions-Policy": "camera=(), microphone=(), geolocation=(), payment=(), usb=()",
}

func securityHeaders(c *gin.Context) {
	h := c.Writer.Header()
	for k, v := range securityHeaderValues {
		h.Set(k, v)
	}
	c.Next()
}

// devCORS allows any origin, for the dev setup only.
func devCORS() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Content-Type",
			"Content-Length",
			"Accept-Encoding",
			"Authorization",
			"accept",
			"origin",
			"Cache-Control",
			"X-Requested-With",
		},
		ExposeHeaders: []string{
			"Content-Length",
			"watcharr-lastviewedseason-saved",
		},
		MaxAge: 12 * time.Hour,
	})
}
