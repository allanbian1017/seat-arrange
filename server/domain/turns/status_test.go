package turns

import "testing"

func TestStatusWords(t *testing.T) {
	for status, word := range map[Status]string{Running: "running", Ended: "ended"} {
		t.Run(word, func(t *testing.T) {
			if status.String() != word {
				t.Error("word", status)
			}
			if got, err := ParseStatus(word); err != nil || got != status {
				t.Error("parsed", got, err)
			}
		})
	}
	for _, unknown := range []string{"", "Running", "Status(0)"} {
		if got, err := ParseStatus(unknown); err == nil {
			t.Errorf("%q became %v", unknown, got)
		}
	}
	if got := Status(0).String(); got != "Status(0)" {
		t.Error(got)
	}
}

func TestEndReasonWords(t *testing.T) {
	for reason, word := range map[EndReason]string{
		NotEnded:       "",
		Finished:       "finished",
		Closed:         "closed",
		ByTeacher:      "teacher",
		Locked:         "locked",
		TeacherRemoved: "teacher_removed",
	} {
		t.Run(word, func(t *testing.T) {
			if reason.String() != word {
				t.Error("word", reason)
			}
			if got, err := ParseEndReason(word); err != nil || got != reason {
				t.Error("parsed", got, err)
			}
		})
	}
	if got, err := ParseEndReason("bored"); err == nil {
		t.Error("became", got)
	}
	if got := EndReason(99).String(); got != "EndReason(99)" {
		t.Error(got)
	}
}
