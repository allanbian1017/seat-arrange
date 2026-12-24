package domain_test

import (
	"testing"

	"seats/domain"
)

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
