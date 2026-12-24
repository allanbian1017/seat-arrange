//go:build dev

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// This file lets anyone sign in as anyone, for tests and developers. It is only in a program built
// with "go build -tags dev". The program on the real site is built without it, so there these
// addresses do not exist, whatever its settings say. See docs/adr/0029.

// DevSignIn reports whether this program was built with a sign-in for tests.
const DevSignIn = true

func (h *Handler) devRoutes(r *gin.Engine) {
	if h.set.Test == nil {
		return
	}
	dev := r.Group("/dev", begin)
	dev.POST("/sign-in", h.testSignIn)
	dev.POST("/clock", h.testClock)
}

type testSignInReq struct {
	Email string `json:"email"`
}

type testClockReq struct {
	Seconds int64 `json:"seconds"`
}

type testClockResp struct {
	Now int64 `json:"now"`
}

func (h *Handler) testSignIn(c *gin.Context) {
	var in testSignInReq
	if !read(c, &in) {
		return
	}
	token, err := h.use.Access.SignIn(c.Request.Context(), in.Email)
	if err != nil {
		refuse(c, err)
		return
	}
	h.setSignIn(c, token, domain.SignedInFor)
	c.JSON(http.StatusOK, emptyResp{})
}

func (h *Handler) testClock(c *gin.Context) {
	var in testClockReq
	if !read(c, &in) {
		return
	}
	at, err := h.set.Test.Skip(c.Request.Context(), in.Seconds)
	if err != nil {
		refuse(c, err)
		return
	}
	c.JSON(http.StatusOK, testClockResp{at})
}
