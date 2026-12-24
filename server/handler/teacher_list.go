package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// teacherReq names one teacher, to add or to remove.
type teacherReq struct {
	Email string `json:"email"`
}

type teacherResp struct {
	Email     string `json:"email"`
	AddedAt   int64  `json:"addedAt"`
	RemovedAt *int64 `json:"removedAt"`
	DeleteAt  *int64 `json:"deleteAt"`
}

type teacherListResp struct {
	Teachers []teacherResp `json:"teachers"`
}

func (h *Handler) listTeachers(c *gin.Context) {
	teachers, err := h.use.Access.Teachers(c.Request.Context())
	if err != nil {
		refuse(c, err)
		return
	}
	list := make([]teacherResp, 0, len(teachers))
	for _, t := range teachers {
		list = append(list, teacherResp{
			Email:     t.Email,
			AddedAt:   t.AddedAt,
			RemovedAt: t.RemovedAt,
			DeleteAt:  t.DeleteAt,
		})
	}
	c.JSON(http.StatusOK, teacherListResp{list})
}

func (h *Handler) addTeacher(c *gin.Context)    { h.changeList(c, h.use.Access.AddTeacher) }
func (h *Handler) removeTeacher(c *gin.Context) { h.changeList(c, h.use.Access.RemoveTeacher) }

// changeList answers with the new list.
func (h *Handler) changeList(
	c *gin.Context, change func(ctx context.Context, address string, now int64) error,
) {
	var in teacherReq
	if !read(c, &in) {
		return
	}
	if err := change(c.Request.Context(), in.Email, now(c)); err != nil {
		refuse(c, err)
		return
	}
	h.listTeachers(c)
}
