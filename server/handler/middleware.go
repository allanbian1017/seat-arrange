package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// What runs before the handlers. routes.go says for which addresses. When one of these refuses a
// request, its handler never runs. What concerns browsers is in browser_security.go.

// begin limits how long an answer may take.
func begin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Header("Cache-Control", "no-store")
	c.Next()
}

const emailKey = "email"

// teacherOnly lets in only signed-in teachers who are still on the allowed list. Whether the token
// in their cookie is good is for the use case to say.
func (h *Handler) teacherOnly(c *gin.Context) {
	cookie, err := c.Request.Cookie(h.secureName(signInCookie))
	if err != nil {
		refuse(c, domain.ErrSignedOut)
		return
	}
	email, err := h.use.Access.Verify(c.Request.Context(), cookie.Value)
	if err == nil {
		err = h.use.Uptime.Awake(c.Request.Context())
	}
	if err != nil {
		refuse(c, err)
		return
	}
	c.Set(emailKey, email)
}

// adminOnly comes after teacherOnly.
func (h *Handler) adminOnly(c *gin.Context) {
	if !h.use.Access.IsAdmin(caller(c).Email) {
		refuse(c, domain.ErrNotAdmin)
	}
}

// caller is the teacher whom teacherOnly let in.
func caller(c *gin.Context) domain.Caller {
	return domain.Caller{Email: c.GetString(emailKey)}
}

const visitorKey = "visitor" // where the name waits for the handler, during one request

// visitor gives every browser a random name, to slow down guessing. It is never a network address,
// because a school often shares one.
func (h *Handler) visitor(c *gin.Context) {
	cookie, err := c.Request.Cookie(h.secureName(visitorCookie))
	if err == nil && domain.ValidID(cookie.Value) {
		c.Set(visitorKey, cookie.Value)
		return
	}
	id := domain.NewID()
	c.Set(visitorKey, id)
	h.setCookie(c, visitorCookie, id, 0)
}
