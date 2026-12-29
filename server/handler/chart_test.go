package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"seats/domain"
)

const chartJSON = `{
	"title": "三年甲班", "cols": 2, "rows": 1, "frontAtTop": true,
	"students": [{"id": "s1", "no": "1", "name": "Ann"}], "seats": [null, "s1"], "locked": ["s1"]
}`

func content() domain.Content {
	return domain.Content{
		Title:      "三年甲班",
		Cols:       2,
		Rows:       1,
		FrontAtTop: true,
		Students:   []domain.Student{{ID: "s1", No: "1", Name: "Ann"}},
		Seats:      []*string{nil, new("s1")},
		Locked:     []string{"s1"},
	}
}

func state() *domain.ChartState {
	return &domain.ChartState{Now: now, Chart: &domain.Chart{
		Content: content(), ID: id, Owner: lin, AllLocked: true, Revision: 7, UpdatedAt: now,
	}}
}

// stateJSON is state as a page gets it. The owner stays on the server.
const stateJSON = `{"chart": {
	"id": "` + id + `", "allLocked": true, "revision": 7, "updatedAt": 1799632800,
	"title": "三年甲班", "cols": 2, "rows": 1, "frontAtTop": true,
	"students": [{"id": "s1", "no": "1", "name": "Ann"}], "seats": [null, "s1"], "locked": ["s1"]
}, "round": null, "now": 1799632800}`

func byLin() domain.Caller { return domain.Caller{Email: lin} }

func TestCreateChart(t *testing.T) {
	t.Parallel()
	s := signedIn(t, lin)
	s.charts.EXPECT().Create(mock.Anything, byLin(), content()).Return(state(), nil)
	requireAnswer(t, s.send("POST", "/charts", chartJSON), http.StatusOK, stateJSON)
}

func TestOpenChart(t *testing.T) {
	t.Parallel()
	s := signedIn(t, lin)
	s.charts.EXPECT().Open(mock.Anything, byLin(), id).Return(state(), nil)
	requireAnswer(t, s.send("GET", "/charts/"+id, ""), http.StatusOK, stateJSON)
}

func TestEmptyListsAreNotNull(t *testing.T) {
	t.Parallel()
	s := signedIn(t, lin)
	empty := &domain.ChartState{Chart: &domain.Chart{ID: id}}
	s.charts.EXPECT().Open(mock.Anything, byLin(), id).Return(empty, nil)
	body := s.send("GET", "/charts/"+id, "").Body.String()
	assert.Contains(t, body, `"students":[]`)
	assert.Contains(t, body, `"seats":[]`)
	assert.Contains(t, body, `"locked":[]`)
}

func TestChangesThatSendTheWholeChart(t *testing.T) {
	t.Parallel()
	saved := &domain.SavedChart{Content: content(), Revision: 6}
	stale := &domain.Error{Kind: domain.Conflict, Code: "stale", Detail: state()}
	staleJSON := `{"error": "stale", ` + stateJSON[1:] // the newest chart comes along (R26)
	body := toJSON(t, saved)
	tests := []struct {
		name, method, path string
		expect             func(s *site) *mock.Call
	}{
		{"save", "PUT", "", func(s *site) *mock.Call {
			return s.charts.EXPECT().Save(mock.Anything, byLin(), id, saved).Call
		}},
		{"lock", "POST", "/lock", func(s *site) *mock.Call {
			shown := domain.RoundRef{ChartID: id}
			return s.charts.EXPECT().Lock(mock.Anything, byLin(), shown, saved).Call
		}},
		{"unlock", "POST", "/unlock", func(s *site) *mock.Call {
			return s.charts.EXPECT().Unlock(mock.Anything, byLin(), id, saved).Call
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := signedIn(t, lin)
			tt.expect(s).Return(state(), nil).Once()
			requireAnswer(
				t,
				s.send(tt.method, "/charts/"+id+tt.path, body),
				http.StatusOK,
				stateJSON,
			)
			tt.expect(s).Return(nil, stale).Once()
			w := s.send(tt.method, "/charts/"+id+tt.path, body)
			requireAnswer(t, w, http.StatusConflict, staleJSON)
		})
	}
}

func TestLockNamesTheTurnsItEnds(t *testing.T) {
	t.Parallel()
	saved := &domain.SavedChart{Content: content(), Revision: 6}
	shown := domain.RoundRef{ChartID: id, Link: "k7m2"}
	s := signedIn(t, lin)
	s.charts.EXPECT().Lock(mock.Anything, byLin(), shown, saved).Return(state(), nil)
	body := `{"link": "k7m2", ` + toJSON(t, saved)[1:]
	requireAnswer(t, s.send("POST", "/charts/"+id+"/lock", body), http.StatusOK, stateJSON)
}

// Deleting and restoring answer with the list, because that is the screen they happen on.
func TestListDeleteAndRestore(t *testing.T) {
	t.Parallel()
	list := []domain.Chart{
		{ID: "a", Content: domain.Content{Title: "A"}, Owner: lin, UpdatedAt: 5},
		{ID: "b", UpdatedAt: 4, DeletedAt: new(int64(4))},
	}
	const want = `{"charts": [
		{"id": "a", "title": "A", "updatedAt": 5, "deletedAt": null},
		{"id": "b", "title": "", "updatedAt": 4, "deletedAt": 4}
	]}`
	s := signedIn(t, lin)
	s.charts.EXPECT().List(mock.Anything, byLin()).Return(list, nil).Times(3)
	s.charts.EXPECT().Delete(mock.Anything, byLin(), id).Return(nil).Once()
	s.charts.EXPECT().Restore(mock.Anything, byLin(), id).Return(nil).Once()
	requireAnswer(t, s.send("GET", "/charts", ""), http.StatusOK, want)
	requireAnswer(t, s.send("DELETE", "/charts/"+id, ""), http.StatusOK, want)
	requireAnswer(t, s.send("POST", "/charts/"+id+"/restore", ""), http.StatusOK, want)

	const notFound = `{"error":"not_found"}`
	s.charts.EXPECT().Delete(mock.Anything, byLin(), id).Return(domain.ErrNotFound).Once()
	s.charts.EXPECT().Restore(mock.Anything, byLin(), id).Return(domain.ErrNotFound).Once()
	requireAnswer(t, s.send("DELETE", "/charts/"+id, ""), http.StatusNotFound, notFound)
	requireAnswer(
		t,
		s.send("POST", "/charts/"+id+"/restore", ""),
		http.StatusNotFound,
		notFound,
	)

	s.charts.EXPECT().List(mock.Anything, byLin()).Return(nil, nil).Once()
	requireAnswer(t, s.send("GET", "/charts", ""), http.StatusOK, `{"charts": []}`)
}
