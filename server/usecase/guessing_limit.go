package usecase

import (
	"sync"

	"seats/domain"
)

const (
	wrongCodes  = 5  // in a row, before a browser has to wait
	waitSeconds = 30 // R41
	lostLinks   = 20 // lookups of links that do not exist, a second
	remembered  = 10_000
)

// guard slows down guessing. It lives in memory only; a restart forgets it, which does no harm.
type guard struct {
	mu sync.Mutex
	// By a random cookie, and never by network address: a school often shares one.
	visitors map[string]*visitor
	links    map[string]bool // class links seen working
	second   int64
	lost     int
}

func newGuard() guard { return guard{visitors: map[string]*visitor{}, links: map[string]bool{}} }

type visitor struct {
	wrong int
	until int64 // has to wait until then
	seen  int64
}

func (g *guard) wait(id string, now int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if v := g.visitors[id]; v != nil && v.until > now {
		return v.until - now
	}
	return 0
}

// result counts wrong codes in a row, and returns how long the browser has to wait now.
func (g *guard) result(id string, right bool, now int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if right {
		delete(g.visitors, id)
		return 0
	}
	if len(g.visitors) >= remembered {
		for id, v := range g.visitors {
			if v.seen < now-domain.Hour || len(g.visitors) >= 2*remembered {
				delete(g.visitors, id)
			}
		}
	}
	v := g.visitors[id]
	if v == nil {
		v = &visitor{}
		g.visitors[id] = v
	}
	v.seen = now
	if v.wrong++; v.wrong >= wrongCodes {
		v.wrong, v.until = 0, now+waitSeconds
		return waitSeconds
	}
	return 0
}

// mayLookUp limits what strangers can make the database do. Links already seen working are not
// affected.
func (g *guard) mayLookUp(link string, now int64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.second != now {
		g.second, g.lost = now, 0
	}
	return g.links[link] || g.lost < lostLinks
}

func (g *guard) lookedUp(link string, found bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !found {
		g.lost++
		return
	}
	if len(g.links) >= remembered {
		clear(g.links)
	}
	g.links[link] = true
}
