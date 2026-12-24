package handler

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"seats/usecase"
)

// teacherPage hands out a teacher's page, or the sign-in page to anyone who is not signed in.
func (h *Handler) teacherPage(c *gin.Context) {
	// If the database cannot be asked, the page itself says that the server is unavailable.
	if _, err := h.signedIn(c); errors.Is(err, usecase.ErrSignedOut) {
		c.Header("Content-Security-Policy", signInPolicy)
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin") // Google checks which site asks
		c.Header("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
		h.page(c, "signin.html")
		return
	}
	h.page(c, "index.html")
}

func (h *Handler) studentPage(c *gin.Context) { h.page(c, "student.html") }

func (h *Handler) page(c *gin.Context, name string) {
	c.Header("Cache-Control", "no-store, no-transform") // so that Cloudflare adds no scripts to the page
	c.File(filepath.Join(h.WebDir, name))
}

// asset hands out scripts and styles. Their names change with their content, so browsers can keep them.
func (h *Handler) asset(c *gin.Context) {
	name := filepath.Join(h.WebDir, "assets", filepath.Base(c.Param("file")))
	info, err := os.Stat(name)
	if err != nil || info.IsDir() || strings.HasPrefix(filepath.Base(name), ".") {
		http.NotFound(c.Writer, c.Request)
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.File(name)
}
