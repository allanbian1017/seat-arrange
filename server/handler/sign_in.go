package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// googleSignInReq holds the token that Google's button gave the sign-in page.
type googleSignInReq struct {
	Credential string `json:"credential"`
}

type signInConfigResp struct {
	ClientID string `json:"clientId"` // of Google sign-in
	Dev      bool   `json:"dev"`      // anyone may sign in as anyone
}

type meResp struct {
	Email string `json:"email"`
	Admin bool   `json:"admin"`
}

// googleSignIn answers with a cookie that holds a token of our own.
func (h *Handler) googleSignIn(c *gin.Context) {
	var in googleSignInReq
	if !read(c, &in) {
		return
	}
	token, err := h.use.Access.SignInWithGoogle(c.Request.Context(), in.Credential)
	if err != nil {
		refuse(c, err)
		return
	}
	h.setSignIn(c, token, domain.SignedInFor)
	c.JSON(http.StatusOK, emptyResp{})
}

func (h *Handler) signOut(c *gin.Context) {
	h.setSignIn(c, "", -1)
	c.JSON(http.StatusOK, emptyResp{})
}

func (h *Handler) signInConfig(c *gin.Context) {
	c.JSON(http.StatusOK, signInConfigResp{h.set.ClientID, h.set.Test != nil})
}

func (h *Handler) me(c *gin.Context) {
	email := caller(c).Email
	c.JSON(http.StatusOK, meResp{email, h.use.Access.IsAdmin(email)})
}
