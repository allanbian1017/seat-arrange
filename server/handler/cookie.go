package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	// signInCookie holds the token that keeps a teacher signed in.
	signInCookie = "seats"
	// visitorCookie holds the random name of a browser that opened a class link.
	visitorCookie = "visitor"
)

// secureName makes the browser accept a cookie only from this exact address, over https.
func (h *Handler) secureName(name string) string {
	if h.secure() {
		return "__Host-" + name
	}
	return name
}

func (h *Handler) setCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: h.secureName(name), Value: value, Path: "/", MaxAge: maxAge,
		// The website is on the same domain, so its requests still bring a Strict cookie.
		HttpOnly: true, Secure: h.secure(), SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) setSignIn(c *gin.Context, token string, maxAge int) {
	h.setCookie(c, signInCookie, token, maxAge)
}
