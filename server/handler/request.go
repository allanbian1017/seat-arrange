package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

const (
	nowKey   = "now"
	emailKey = "email"
)

// begin notes the moment a request arrived, and limits how long an answer may take. Rules use that
// moment and never look at the clock again.
func (h *Handler) begin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Set(nowKey, h.set.Now().Unix())
	c.Header("Cache-Control", "no-store")
	c.Next()
}

func now(c *gin.Context) int64 { return c.GetInt64(nowKey) }

func caller(c *gin.Context) domain.Caller {
	return domain.Caller{Email: c.GetString(emailKey), Now: now(c)}
}

var errBadRequest = &domain.Error{Kind: domain.Invalid, Code: "bad_request"}

// emptyResp says only that it worked.
type emptyResp struct{}

// read decodes the request, or answers that it cannot. Gin's own binding would let two things pass
// that are refused here: fields nobody expects, so a page cannot slip in a time or a student, and
// anything after the end.
func read(c *gin.Context, into any) bool {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		refuse(c, errBadRequest)
		return false
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		refuse(c, errBadRequest)
		return false
	}
	return true
}
