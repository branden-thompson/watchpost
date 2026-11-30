package apptest

// deadlock.go — what a test of the shared lock's paths runs on: how many times
// each path runs, how long a step may take, and the watch that names a stall
// with every goroutine's stack (0.19.6 D-16, design AP-3.6, D-97).

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// DeadlockIterations is how many times each path of a deadlock test runs
// alongside the others.
const DeadlockIterations = 200

// DeadlockBound is how long a deadlock test waits for the next step to finish, an
// iteration of any path or the quit, before the race detector's slowdown. It
// bounds progress, not the whole run (0.19.6 A-35): the paths' own work, the
// station's pool scan and the config file's writes, is outside the lock and
// took 3.4 s for the 200 iterations on the developer's machine, while a
// deadlock stops every step at once.
const DeadlockBound = 2 * time.Second

// WatchStalls waits for done, failing with every goroutine's stack when the
// step count does not move for one bound. Bounded by the steps (P10-02): a
// round that does not fail saw the count move, so a run of total steps takes
// at most total+1 such rounds and then the one that finds it done; a round
// past those is a count the caller got wrong, and fails as such.
func WatchStalls(t *testing.T, done <-chan struct{}, steps *atomic.Int64, total int64, bound time.Duration) {
	t.Helper()
	last := int64(-1)
	tick := time.NewTicker(bound)
	defer tick.Stop()
	for range total + 2 { // a round per step at most, the first, and the one that finds them done (P10-02)
		select {
		case <-done:
			return
		case <-tick.C:
			now := steps.Load()
			if now != last {
				last = now
				continue
			}
			buf := make([]byte, 1<<20)
			n := runtime.Stack(buf, true)
			t.Fatalf("no step of the shared lock's paths or stopAll finished in %v after step %d: a section is waiting on itself or on a quit that holds it.\n%s",
				bound, now, buf[:n])
		}
	}
	t.Fatalf("the paths ran more rounds than their %d steps allow: the step total given is wrong", total)
}
