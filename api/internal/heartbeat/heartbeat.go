// Package heartbeat remembers when each background job last ran, for the platform health screen.
// It lives in memory, so a restart clears it until the next run.
package heartbeat

import (
	"sync"
	"time"
)

var (
	mu   sync.Mutex
	last = map[string]time.Time{}
)

// Beat notes that the named job has just run.
func Beat(name string) {
	mu.Lock()
	last[name] = time.Now().UTC()
	mu.Unlock()
}

// Last returns when the named job last ran, and false when it has not run since the server started.
func Last(name string) (time.Time, bool) {
	mu.Lock()
	defer mu.Unlock()
	t, ok := last[name]
	return t, ok
}
