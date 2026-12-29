package repo

import (
	"fmt"

	"seats/domain"
	"seats/domain/turns"
)

// storedRound is a round as the database holds it: with words for what is an enum in domain. See
// docs/adr/0032-enums-stored-as-words.md.
type storedRound struct {
	domain.Round

	Status    string  `firestore:"status"`
	EndReason *string `firestore:"endReason"` // null while the round runs
}

func storedRoundOf(r *domain.Round) *storedRound {
	stored := &storedRound{Round: *r, Status: r.Status.String()}
	if r.EndReason != turns.NotEnded {
		stored.EndReason = new(r.EndReason.String())
	}
	return stored
}

func (s *storedRound) round() (domain.Round, error) {
	r := s.Round
	var err error
	if r.Status, err = turns.ParseStatus(s.Status); err != nil {
		return domain.Round{}, fmt.Errorf("read round: %w", err)
	}
	if s.EndReason != nil {
		if r.EndReason, err = turns.ParseEndReason(*s.EndReason); err != nil {
			return domain.Round{}, fmt.Errorf("read round: %w", err)
		}
	}
	return r, nil
}
