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
	h.setCookie(c, "seats", token, maxAge)
}

// signedIn returns the email address of the teacher who sent this request.
func (h *Handler) signedIn(c *gin.Context) (string, error) {
	cookie, err := c.Request.Cookie(h.secureName("seats"))
	if err != nil {
		return "", domain.ErrSignedOut
	}
	return h.use.Access.SignedIn(c.Request.Context(), cookie.Value, now(c))
}

// teacherOnly lets in only signed-in teachers who are still on the allowed list.
func (h *Handler) teacherOnly(c *gin.Context) {
	email, err := h.signedIn(c)
	if err == nil {
		err = h.use.Uptime.Awake(c.Request.Context(), now(c))
	}
	if err != nil {
		refuse(c, err)
		return
	}
	c.Set(emailKey, email)
}

func (h *Handler) adminOnly(c *gin.Context) {
	if !h.use.Access.IsAdmin(caller(c).Email) {
		refuse(c, domain.ErrNotAdmin)
	}
}

// googleSignIn answers with a cookie that holds a token of our own.
func (h *Handler) googleSignIn(c *gin.Context) {
	var in googleSignInReq
	if !read(c, &in) {
		return
	}
	token, err := h.use.Access.SignInWithGoogle(c.Request.Context(), in.Credential, now(c))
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
