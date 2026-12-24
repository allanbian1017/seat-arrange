package model

import "testing"

func TestLinksAreEvenlyRandom(t *testing.T) {
	const n = 31_000
	counts := [LinkLength]map[byte]int{}
	for i := range counts {
		counts[i] = map[byte]int{}
	}
	for range n {
		link := NewLink()
		if !ValidLink(link) {
			t.Fatal(link)
		}
		for i := range counts {
			counts[i][link[i]]++
		}
	}
	for i, count := range counts {
		for _, letter := range LinkAlphabet {
			if c := count[byte(letter)]; c < 800 || c > 1200 { // 1000 on average, 32 standard deviation
				t.Errorf("place %d: %c appears %d times", i, letter, c)
			}
		}
	}
}
