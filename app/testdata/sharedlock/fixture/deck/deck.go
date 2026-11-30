package deck

import "sync"

// Deck is the planted holder of the shared lock in another of the tree's
// packages, as the deck and the map data hold the root's.
type Deck struct {
	mu *sync.Mutex
}

// Stop takes the shared lock.
func (d *Deck) Stop() { d.mu.Lock(); defer d.mu.Unlock() }

// Halt is a package function that reaches Stop.
func Halt(d *Deck) { d.Stop() }
