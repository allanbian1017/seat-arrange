package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// headers go with every answer. Answers are only data, so a browser may never show one as a page.
func (h *Handler) headers(c *gin.Context) {
	c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	c.Header("X-Content-Type-Options", "nosniff")
	if h.secure() {
		c.Header("Strict-Transport-Security", "max-age=31536000")
	}
}

// onlyWebsite lets the pages of our website read answers and make changes. The website has an
// address of its own, so a browser refuses that unless we allow it. No other site can do either.
// https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS
func (h *Handler) onlyWebsite() gin.HandlerFunc {
	others := http.NewCrossOriginProtection()
	return func(c *gin.Context) {
		c.Header("Vary", "Origin")
		origin := c.GetHeader("Origin")
		if origin == "" || origin != h.set.WebOrigin {
			if err := others.Check(c.Request); err != nil {
				c.String(http.StatusForbidden, err.Error())
				c.Abort()
			}
			return
		}
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true") // with our cookies
		// Browsers ask before a change whether it is allowed, and may remember the answer.
		if c.Request.Method == http.MethodOptions {
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
			c.Header("Access-Control-Allow-Headers", "Content-Type")
			c.Header("Access-Control-Max-Age", "7200")
			c.AbortWithStatus(http.StatusNoContent)
		}
	}
}
