package core

import (
	"sync"
	"time"
)

// WaitWithTimeout waits for the given wait groups, up to the timeout
//
// Returns false if the timeout expired before all the wait groups were done.
func WaitWithTimeout(timeout time.Duration, waitGroups ...*sync.WaitGroup) bool {
	done := make(chan struct{})
	go func() {
		for _, waitGroup := range waitGroups {
			waitGroup.Wait()
		}
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
