package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

func TestValidLink(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		link string
		want bool
	}{
		{name: "one of ours", link: domain.NewLink(), want: true},
		{name: "nothing", link: ""},
		{name: "too short", link: "abc"},
		{name: "too long", link: domain.NewLink() + "2"},
		{name: "capital letters", link: "ABCDEFGHJKMN"},
		{name: "a path", link: "../charts/ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, domain.ValidLink(tt.link))
		})
	}
}

func TestLinksAreEvenlyRandom(t *testing.T) {
	t.Parallel()
	const n = 31_000
	counts := [domain.LinkLength]map[byte]int{}
	for i := range counts {
		counts[i] = map[byte]int{}
	}
	for range n {
		link := domain.NewLink()
		if !domain.ValidLink(link) {
			t.Fatal(link)
		}
		for i := range counts {
			counts[i][link[i]]++
		}
	}
	for i, count := range counts {
		for _, letter := range domain.LinkAlphabet {
			// 1000 on average, with a standard deviation of 32.
			if c := count[byte(letter)]; c < 800 || c > 1200 {
				t.Errorf("place %d: %c appears %d times", i, letter, c)
			}
		}
	}
}
