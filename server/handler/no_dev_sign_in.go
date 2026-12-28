//go:build !dev

package handler

import "github.com/gin-gonic/gin"

// DevSignIn reports whether this program was built with a sign-in for tests.
const DevSignIn = false

func (*Handler) devRoutes(*gin.Engine) {}
