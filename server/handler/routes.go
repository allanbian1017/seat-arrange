package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Routes lists every address of the site.
//
// Gin's logger is left out on purpose: it would write down every class link, once there are any. A
// panic needs nothing from Gin either, because Go's own server stops just that request, and names
// no address when it logs it.
func (h *Handler) Routes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode) // the other mode prints every address when the server starts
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
	get(r, "/assets/:file", h.asset)
	get(r, "/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"version": h.Version}) })

	auth := r.Group("/auth", h.begin)
	get(auth, "/config", h.signInConfig)
	auth.POST("/google", h.googleSignIn)
	auth.POST("/sign-out", h.signOut)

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
