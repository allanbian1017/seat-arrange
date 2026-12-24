package handler

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"seats/model"
	"seats/usecase"
)

// secureName makes the browser accept a cookie only from this exact address, over https.
func (h *Handler) secureName(name string) string {
	if h.Secure {
		return "__Host-" + name
	}
	return name
}

func (h *Handler) setCookie(c *gin.Context, name, value string, maxAge int, from http.SameSite) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: h.secureName(name), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: h.Secure, SameSite: from,
	})
}

func (h *Handler) setSignIn(c *gin.Context, token string, maxAge int) {
	// Not Strict: coming back from Google counts as arriving from another site.
	h.setCookie(c, "seats", token, maxAge, http.SameSiteLaxMode)
}

// signedIn returns the email address of the teacher who sent this request.
func (h *Handler) signedIn(c *gin.Context) (string, error) {
	cookie, err := c.Request.Cookie(h.secureName("seats"))
	if err != nil {
		return "", usecase.ErrSignedOut
	}
	return h.Access.SignedIn(c.Request.Context(), cookie.Value, now(c))
}

// teacherOnly lets in only signed-in teachers who are still on the allowed list.
func (h *Handler) teacherOnly(c *gin.Context) {
	email, err := h.signedIn(c)
	if err == nil {
		err = h.Uptime.Awake(c.Request.Context(), now(c))
	}
	if err != nil {
		refuse(c, err)
		return
	}
	c.Set(emailKey, email)
}

func (h *Handler) adminOnly(c *gin.Context) {
	if !h.Access.IsAdmin(caller(c).Email) {
		refuse(c, usecase.ErrNotAdmin)
	}
}

// visitor gives every browser a random name, to slow down guessing. It is never a network address, because a
// school often shares one.
func (h *Handler) visitor(c *gin.Context) {
	if cookie, err := c.Request.Cookie(h.secureName("visitor")); err == nil && model.ValidID(cookie.Value) {
		c.Set(visitorKey, cookie.Value)
		return
	}
	id := model.NewID()
	c.Set(visitorKey, id)
	h.setCookie(c, "visitor", id, 0, http.SameSiteStrictMode)
}

// googleSignIn receives the form that Google's button sends from Google's own address.
// https://developers.google.com/identity/gsi/web/guides/verify-google-id-token
func (h *Handler) googleSignIn(c *gin.Context) {
	back := func(result string) { c.Redirect(http.StatusSeeOther, "/"+result) }
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<16)
	cookie, err := c.Request.Cookie("g_csrf_token")
	if err != nil || cookie.Value == "" ||
		subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(c.PostForm("g_csrf_token"))) != 1 {
		back("?signin=failed")
		return
	}
	token, err := h.Access.SignInWithGoogle(c.Request.Context(), c.PostForm("credential"), now(c))
	switch {
	case errors.Is(err, usecase.ErrNotAllowed):
		back("?signin=denied")
	case err != nil:
		log.Printf("sign-in: %v", err)
		back("?signin=failed")
	default:
		h.setSignIn(c, token, usecase.SignedInFor)
		back("")
	}
}

func (h *Handler) signOut(c *gin.Context) {
	h.setSignIn(c, "", -1)
	c.JSON(http.StatusOK, gin.H{})
}

func (h *Handler) signInConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"clientId": h.ClientID, "dev": h.Test != nil})
}

func (h *Handler) me(c *gin.Context) {
	email := caller(c).Email
	c.JSON(http.StatusOK, gin.H{"email": email, "admin": h.Access.IsAdmin(email)})
}

func (h *Handler) testSignIn(c *gin.Context) {
	var in struct{ Email string }
	if !read(c, &in) {
		return
	}
	token, err := h.Access.SignIn(c.Request.Context(), in.Email, now(c))
	if err != nil {
		refuse(c, err)
		return
	}
	h.setSignIn(c, token, usecase.SignedInFor)
	c.JSON(http.StatusOK, gin.H{})
}

func (h *Handler) testClock(c *gin.Context) {
	var in struct{ Seconds int64 }
	if !read(c, &in) {
		return
	}
	at, err := h.Test.Skip(c.Request.Context(), h.Uptime, in.Seconds)
	if err != nil {
		refuse(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"now": at})
}
