package domain

// Kind says what sort of refusal an Error is. Package handler turns it into an HTTP status.
type Kind int

// The kinds start at one, so a forgotten kind is not mistaken for a real one.
const (
	Invalid Kind = iota + 1
	SignedOut
	Forbidden
	NotFound
	Conflict
	TooMany
)

// Error is a refusal that the page knows how to explain. Any other error means that something
// broke.
type Error struct {
	Kind   Kind
	Code   string
	Detail any // sent along with the code: a Problem, []Obstacle, Seconds, *ChartState or *Turn
}

func (e *Error) Error() string { return e.Code }

// Problem is what is wrong with a chart; see Content.
type Problem string

// Seconds is how long to wait.
type Seconds int64

// Refusals that more than one layer uses.
var (
	ErrSignedOut  = &Error{Kind: SignedOut, Code: "signed_out"}
	ErrNotAllowed = &Error{Kind: Forbidden, Code: "not_allowed"}
	ErrNotAdmin   = &Error{Kind: Forbidden, Code: "not_admin"}
	ErrWrongCode  = &Error{Kind: Forbidden, Code: "wrong_code"}
	ErrNotFound   = &Error{Kind: NotFound, Code: "not_found"}
)
