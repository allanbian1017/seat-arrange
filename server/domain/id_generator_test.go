package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

func TestValidID(t *testing.T) {
	t.Parallel()
	assert.True(t, domain.ValidID(domain.NewID()))
	for _, bad := range []string{"", "short", "../../teachers/lin@sch", domain.NewID() + "2"} {
		assert.False(t, domain.ValidID(bad), bad)
	}
}
