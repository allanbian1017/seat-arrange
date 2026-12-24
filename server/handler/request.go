package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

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
