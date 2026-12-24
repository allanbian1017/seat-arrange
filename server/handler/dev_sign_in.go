package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// Only for tests and developers. Routes leaves these addresses out unless DEV_SIGN_IN is set.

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
	token, err := h.use.Access.SignIn(c.Request.Context(), in.Email, now(c))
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
