package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.ReleaseMode) } // the other mode prints every address when the server starts

// Routes lists every address of the site.
//
// Gin's logger is left out on purpose: it would write down every class link. A panic needs nothing from Gin
// either, because Go's own server stops just that request, and names no address when it logs it.
func (h *Handler) Routes() *gin.Engine {
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true
	r.Use(h.headers, ownPagesOnly())

	// Gin does not answer HEAD by itself. Tools that watch a site ask that way.
	get := func(to gin.IRoutes, path string, handlers ...gin.HandlerFunc) {
		to.Match([]string{http.MethodGet, http.MethodHead}, path, handlers...)
	}

	get(r, "/", h.begin, h.teacherPage)
	get(r, "/admin", h.begin, h.teacherPage)
	get(r, "/c/:link", h.studentPage)
	get(r, "/assets/:file", h.asset)
	get(r, "/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"version": h.Version}) })

	auth := r.Group("/auth", h.begin)
	get(auth, "/config", h.signInConfig)
	auth.POST("/google", h.googleSignIn)
	auth.POST("/sign-out", h.signOut)

	student := r.Group("/api/c/:link", h.begin, h.visitor)
	student.POST("/status", h.studentStatus)
	student.POST("/confirm", h.confirmSeat)

	teacher := r.Group("/api", h.begin, h.teacherOnly)
	get(teacher, "/me", h.me)
	get(teacher, "/charts", h.listCharts)
	teacher.POST("/charts", h.createChart)
	get(teacher, "/charts/:id", h.openChart)
	teacher.PUT("/charts/:id", h.saveChart)
	teacher.DELETE("/charts/:id", h.deleteChart)
	teacher.POST("/charts/:id/restore", h.restoreChart)
	teacher.POST("/charts/:id/lock", h.lockChart)
	teacher.POST("/charts/:id/unlock", h.unlockChart)
	teacher.POST("/charts/:id/turns", h.startTurns)
	teacher.POST("/charts/:id/turns/check", h.checkTurns)
	teacher.POST("/charts/:id/turns/cancel", h.cancelPick)
	teacher.POST("/charts/:id/turns/closing", h.setClosing)
	teacher.POST("/charts/:id/turns/end", h.endTurns)

	admin := teacher.Group("/teachers", h.adminOnly)
	get(admin, "", h.listTeachers)
	admin.POST("", h.addTeacher)
	admin.DELETE("", h.removeTeacher)

	if h.Test != nil {
		dev := r.Group("/dev", h.begin)
		dev.POST("/sign-in", h.testSignIn)
		dev.POST("/clock", h.testClock)
	}
	return r
}

// ownPagesOnly accepts changes only from the site's own pages. Google's button posts from Google's address,
// and brings its own proof instead; see googleSignIn.
func ownPagesOnly() gin.HandlerFunc {
	own := http.NewCrossOriginProtection()
	own.AddInsecureBypassPattern("POST /auth/google")
	return func(c *gin.Context) {
		if err := own.Check(c.Request); err != nil {
			c.String(http.StatusForbidden, err.Error())
			c.Abort()
		}
	}
}

const (
	policy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; " +
		"connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
	// Only the sign-in page may contact Google.
	// https://developers.google.com/identity/gsi/web/guides/get-google-api-clientid#content_security_policy
	signInPolicy = "default-src 'none'; script-src 'self' https://accounts.google.com/gsi/client; " +
		"style-src 'self' https://accounts.google.com/gsi/style; img-src 'self' data:; " +
		"connect-src 'self' https://accounts.google.com/gsi/; frame-src https://accounts.google.com/gsi/; " +
		"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
)

func (h *Handler) headers(c *gin.Context) {
	c.Header("Content-Security-Policy", policy)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "same-origin")
	c.Header("Cross-Origin-Opener-Policy", "same-origin")
	if h.Secure {
		c.Header("Strict-Transport-Security", "max-age=31536000")
		// Cloudflare tells how the visitor reached it. Without https, nobody can sign in.
		if strings.Contains(c.GetHeader("Cf-Visitor"), `"scheme":"http"`) {
			c.Redirect(http.StatusPermanentRedirect, h.Origin+c.Request.URL.RequestURI())
			c.Abort()
		}
	}
}
