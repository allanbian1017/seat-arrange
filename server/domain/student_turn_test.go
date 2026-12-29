package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

func TestTurnStateWords(t *testing.T) {
	t.Parallel()
	for state, word := range map[domain.TurnState]string{
		domain.TurnWaiting:  "waiting",
		domain.TurnChoosing: "choosing",
		domain.TurnSeated:   "seated",
		domain.TurnOut:      "out",
		domain.TurnEnded:    "ended",
		domain.TurnClosed:   "closed",
		0:                   "TurnState(0)",
	} {
		t.Run(word, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, word, state.String())
		})
	}
}
