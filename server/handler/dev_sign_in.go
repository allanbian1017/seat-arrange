package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// Only for tests and developers. Routes leaves these addresses out unless DEV_SIGN_IN is set.

func (h *Handler) testSignIn(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
	}
	if !read(c, &in) {
		return
	}
	token, err := h.Access.SignIn(c.Request.Context(), in.Email, now(c))
	if err != nil {
		refuse(c, err)
		return
	}
	h.setSignIn(c, token, domain.SignedInFor)
	c.JSON(http.StatusOK, gin.H{})
}

func (h *Handler) testClock(c *gin.Context) {
	var in struct {
		Seconds int64 `json:"seconds"`
	}
	if !read(c, &in) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"now": h.Test.Skip(in.Seconds)})
}
