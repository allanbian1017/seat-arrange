package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

// room is a chart of 3 × 2 with the students s1 to s5, of whom s1 has the first seat.
func room() domain.Content {
	return domain.Content{
		Title: "三年甲班",
		Cols:  3,
		Rows:  2,
		Students: []domain.Student{
			{ID: "s1", No: "1"}, {ID: "s2", No: "2"}, {ID: "s3"}, {ID: "s4"}, {ID: "s5"},
		},
		Seats: []*string{new("s1"), nil, nil, nil, nil, nil},
	}
}

func TestProblem(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(c *domain.Content)
		want   string
	}{
		{"a good chart", func(*domain.Content) {}, ""},
		{"a title of 80", func(c *domain.Content) { c.Title = strings.Repeat("字", 80) }, ""},
		{"a title of 81", func(c *domain.Content) { c.Title = strings.Repeat("字", 81) }, "title"},
		{"13 columns", func(c *domain.Content) { c.Cols = 13 }, "size"},
		{"no rows", func(c *domain.Content) { c.Rows = 0 }, "size"},
		{"501 students", func(c *domain.Content) {
			c.Students = make([]domain.Student, 501)
		}, "too_many_students"},
		{
			"a student listed twice",
			func(c *domain.Content) { c.Students[1].ID = "s1" },
			"student_id",
		},
		{
			"a student without an id",
			func(c *domain.Content) { c.Students[1].ID = "" },
			"student_id",
		},
		{"a very long name", func(c *domain.Content) {
			c.Students[1].Name = strings.Repeat("字", 201)
		}, "student_text"},
		{"too few seats", func(c *domain.Content) { c.Seats = c.Seats[:1] }, "seats"},
		{"a student in two seats", func(c *domain.Content) { c.Seats[1] = new("s1") }, "seats"},
		{"a seat for a stranger", func(c *domain.Content) { c.Seats[1] = new("x") }, "seats"},
		{"a lock", func(c *domain.Content) { c.Locked = []string{"s1"} }, ""},
		{"a lock without a seat", func(c *domain.Content) { c.Locked = []string{"s2"} }, "locked"},
		{
			"a lock listed twice",
			func(c *domain.Content) { c.Locked = []string{"s1", "s1"} },
			"locked",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := room()
			tt.change(&c)
			assert.Equal(t, tt.want, c.Problem())
		})
	}
}

func TestSameSeating(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(c *domain.Content)
		want   bool
	}{
		{
			"another title and view",
			func(c *domain.Content) { c.Title, c.FrontAtTop = "x", true },
			true,
		},
		{"the same locks in another order", func(c *domain.Content) {
			c.Locked = []string{"s2", "s1"}
		}, true},
		{"another size", func(c *domain.Content) { c.Cols, c.Rows = 2, 3 }, false},
		{"a student less", func(c *domain.Content) { c.Students = c.Students[:4] }, false},
		{"another name", func(c *domain.Content) { c.Students[4].Name = "x" }, false},
		{"another seat", func(c *domain.Content) {
			c.Seats[0], c.Seats[2] = nil, c.Seats[0]
		}, false},
		{"another lock", func(c *domain.Content) { c.Locked = []string{"s1", "s3"} }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before, after := room(), room()
			before.Locked, after.Locked = []string{"s1", "s2"}, []string{"s1", "s2"}
			tt.change(&after)
			assert.Equal(t, tt.want, before.SameSeating(&after))
		})
	}
}

func TestNormalizeLeavesNoNull(t *testing.T) {
	t.Parallel()
	var c domain.Content
	c.Normalize()
	assert.NotNil(t, c.Students)
	assert.NotNil(t, c.Seats)
	assert.NotNil(t, c.Locked)
}
