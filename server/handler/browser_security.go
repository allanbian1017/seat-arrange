package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ownPagesOnly accepts changes only from the site's own pages. Google's button posts from Google's
// address, and brings its own proof instead; see googleSignIn.
func ownPagesOnly() gin.HandlerFunc {
	own := http.NewCrossOriginProtection()
	own.AddInsecureBypassPattern("POST /auth/google")
	return func(c *gin.Context) {
		if err := own.Check(c.Request); err != nil {
			c.String(http.StatusForbidden, err.Error())
			c.Abort()
		}
	}
}

const (
	policy = "default-src 'none'; script-src 'self'; style-src 'self'; " +
		"img-src 'self' data: blob:; connect-src 'self'; " +
		"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
	// Only the sign-in page may contact Google.
	// https://developers.google.com/identity/gsi/web/guides/get-google-api-clientid
	signInPolicy = "default-src 'none'; " +
		"script-src 'self' https://accounts.google.com/gsi/client; " +
		"style-src 'self' https://accounts.google.com/gsi/style; " +
		"img-src 'self' data:; " +
		"connect-src 'self' https://accounts.google.com/gsi/; " +
		"frame-src https://accounts.google.com/gsi/; " +
		"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
)

func (h *Handler) headers(c *gin.Context) {
	c.Header("Content-Security-Policy", policy)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "same-origin")
	c.Header("Cross-Origin-Opener-Policy", "same-origin")
	if h.Secure {
		c.Header("Strict-Transport-Security", "max-age=31536000")
	}
}
