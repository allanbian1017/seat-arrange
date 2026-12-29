package handler_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"seats/domain"
	"seats/domain/turns"
)

const limit = 10 * domain.Minute

// round has s2 choosing now for the second time, s3 waiting, and s4 in a seat.
func round() *domain.Round {
	r := &domain.Round{Link: link, ChartID: id, Owner: lin}
	r.Round = turns.New([]turns.Student{
		{StudentID: "s2", No: "2", Code: "code2", Misses: 1},
		{StudentID: "s3", No: "3", Code: "code3"},
	}, now, now+domain.Hour, limit)
	seated := turns.Student{
		StudentID: "s4", No: "4", Code: "code4", Pick: &turns.Pick{Row: 1, Col: 2, At: now},
	}
	r.Students = append(r.Students, seated)
	return r
}

// turnsJSON is state with round, as a teacher's page gets it.
func turnsJSON() string {
	const running = `"round": {
		"link": "` + link + `", "status": "running", "endReason": null,
		"openAt": 1799632800, "closeAt": 1799636400, "limitSeconds": 600,
		"needsUntil": 1799634600, "choosing": "s2",
		"students": [
			{"studentId": "s2", "code": "code2", "misses": 1, "pick": null,
				"startAt": 1799632800, "endAt": 1799633400},
			{"studentId": "s3", "code": "code3", "misses": 0, "pick": null,
				"startAt": 1799633400, "endAt": 1799634000},
			{"studentId": "s4", "code": "code4", "misses": 0,
				"pick": {"row": 1, "col": 2, "at": 1799632800}, "startAt": null, "endAt": null}
		]
	}`
	return strings.Replace(stateJSON, `"round": null`, running, 1)
}

func duringTurns() *domain.ChartState {
	s := state()
	s.Round = round()
	return s
}

func TestOpenChartWithTurns(t *testing.T) {
	t.Parallel()
	s := signedIn(t, lin)
	s.charts.EXPECT().Open(mock.Anything, byLin(), id).Return(duringTurns(), nil)
	requireAnswer(t, s.send("GET", "/charts/"+id, ""), http.StatusOK, turnsJSON())
}

func plan() *domain.Plan {
	return &domain.Plan{
		Chart:        domain.SavedChart{Content: content(), Revision: 6},
		Students:     []string{"s2", "s3"},
		OpenAt:       now,
		CloseAt:      now + domain.Hour,
		LimitSeconds: limit,
	}
}

func TestCheckTurns(t *testing.T) {
	t.Parallel()
	s := signedIn(t, lin)
	students := []turns.Student{{StudentID: "s2"}, {StudentID: "s3"}}
	planned := turns.New(students, now, now+domain.Hour, limit)
	s.rounds.EXPECT().Check(mock.Anything, byLin(), id, plan()).
		Return(&domain.PlanCheck{
			Round: planned, Obstacles: []domain.Obstacle{{Code: "all_locked"}}, Now: now,
		}, nil).Once()
	path, body := "/charts/"+id+"/turns/check", toJSON(t, plan())
	requireAnswer(t, s.send("POST", path, body), http.StatusOK, `{
		"periods": [
			{"studentId": "s2", "startAt": 1799632800, "endAt": 1799633400},
			{"studentId": "s3", "startAt": 1799633400, "endAt": 1799634000}
		],
		"problems": [{"code": "all_locked"}], "needsUntil": 1799635200, "now": 1799632800
	}`)

	s.rounds.EXPECT().Check(mock.Anything, byLin(), id, plan()).
		Return(nil, domain.ErrNotFound).Once()
	requireAnswer(t, s.send("POST", path, body), http.StatusNotFound, `{"error":"not_found"}`)
}

func TestChangesToTurns(t *testing.T) {
	t.Parallel()
	ref := domain.RoundRef{ChartID: id, Link: "k7m2"}
	const (
		later  = now + 2*domain.Hour
		cancel = `{"link": "k7m2", "studentId": "s4", "code": "c4"}`
	)
	tests := []struct {
		path, body string
		expect     func(s *site) *mock.Call
	}{
		{"/turns", toJSON(t, plan()), func(s *site) *mock.Call {
			return s.rounds.EXPECT().Start(mock.Anything, byLin(), id, plan()).Call
		}},
		{"/turns/cancel", cancel, func(s *site) *mock.Call {
			pick := domain.PickRef{StudentID: "s4", Code: "c4"}
			return s.rounds.EXPECT().CancelPick(mock.Anything, byLin(), ref, pick).Call
		}},
		{"/turns/closing", `{"link": "k7m2", "closeAt": 1799640000}`, func(s *site) *mock.Call {
			return s.rounds.EXPECT().SetClosing(mock.Anything, byLin(), ref, later).Call
		}},
		{"/turns/end", `{"link": "k7m2"}`, func(s *site) *mock.Call {
			return s.rounds.EXPECT().End(mock.Anything, byLin(), ref).Call
		}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			s := signedIn(t, lin)
			path := "/charts/" + id + tt.path
			tt.expect(s).Return(duringTurns(), nil).Once()
			requireAnswer(t, s.send("POST", path, tt.body), http.StatusOK, turnsJSON())

			// The newest state comes along with the refusal.
			ended := &domain.Error{
				Kind:   domain.Conflict,
				Code:   "turns_ended",
				Detail: duringTurns(),
			}
			tt.expect(s).Return(nil, ended).Once()
			want := `{"error": "turns_ended", ` + turnsJSON()[1:]
			requireAnswer(t, s.send("POST", path, tt.body), http.StatusConflict, want)
		})
	}
}

func TestUnreadableChangesToTurns(t *testing.T) {
	t.Parallel()
	paths := []string{"/turns", "/turns/check", "/turns/cancel", "/turns/closing", "/turns/end"}
	for _, path := range paths {
		// R23: a page cannot say what time it is.
		w := signedIn(t, lin).send("POST", "/charts/"+id+path, `{"now": 1}`)
		requireAnswer(t, w, http.StatusBadRequest, `{"error":"bad_request"}`)
	}
}
