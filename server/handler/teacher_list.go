package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type teacherView struct {
	Email     string `json:"email"`
	AddedAt   int64  `json:"addedAt"`
	RemovedAt *int64 `json:"removedAt"`
	DeleteAt  *int64 `json:"deleteAt"`
}

func (h *Handler) listTeachers(c *gin.Context) {
	teachers, err := h.Access.Teachers(c.Request.Context())
	if err != nil {
		refuse(c, err)
		return
	}
	list := make([]teacherView, 0, len(teachers))
	for _, t := range teachers {
		list = append(list, teacherView{
			Email:     t.Email,
			AddedAt:   t.AddedAt,
			RemovedAt: t.RemovedAt,
			DeleteAt:  t.DeleteAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"teachers": list})
}

func (h *Handler) addTeacher(c *gin.Context)    { h.changeList(c, h.Access.AddTeacher) }
func (h *Handler) removeTeacher(c *gin.Context) { h.changeList(c, h.Access.RemoveTeacher) }

// changeList answers with the new list.
func (h *Handler) changeList(
	c *gin.Context, change func(ctx context.Context, address string, now int64) error,
) {
	var in struct {
		Email string `json:"email"`
	}
	if !read(c, &in) {
		return
	}
	if err := change(c.Request.Context(), in.Email, now(c)); err != nil {
		refuse(c, err)
		return
	}
	h.listTeachers(c)
}
