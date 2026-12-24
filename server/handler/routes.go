package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type healthResp struct {
	Version string `json:"version"`
}

// Routes lists every address of the server. The website has an address of its own, so there are no
// pages here.
//
// Gin's logger is left out on purpose: it would write down every class link. A
// panic needs nothing from Gin either, because Go's own server stops just that request, and names
// no address when it logs it.
func (h *Handler) Routes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode) // the other mode prints every address when the server starts
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true
	r.Use(h.headers, h.onlyWebsite())

	// Gin does not answer HEAD by itself. Tools that watch a site ask that way.
	get := func(to gin.IRoutes, path string, handlers ...gin.HandlerFunc) {
		to.Match([]string{http.MethodGet, http.MethodHead}, path, handlers...)
	}

	get(r, "/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, healthResp{h.set.Version}) })

	auth := r.Group("/auth", h.begin)
	get(auth, "/config", h.signInConfig)
	auth.POST("/google", h.googleSignIn)
	auth.POST("/sign-out", h.signOut)

	student := r.Group("/c/:link", h.begin, h.visitor)
	student.POST("/status", h.studentStatus)
	student.POST("/confirm", h.confirmSeat)

	teacher := r.Group("", h.begin, h.teacherOnly)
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

	if h.set.Test != nil {
		dev := r.Group("/dev", h.begin)
		dev.POST("/sign-in", h.testSignIn)
		dev.POST("/clock", h.testClock)
	}
	return r
}
