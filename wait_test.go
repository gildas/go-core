package core_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/gildas/go-core"
)

// startWork starts a goroutine that is done after the given duration
func startWork(duration time.Duration) *sync.WaitGroup {
	var waitGroup sync.WaitGroup

	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		time.Sleep(duration)
	}()
	return &waitGroup
}

func TestWaitWithTimeoutShouldSucceedWhenAllDone(t *testing.T) {
	start := time.Now()
	ok := core.WaitWithTimeout(time.Second, startWork(10*time.Millisecond), startWork(20*time.Millisecond))
	assert.True(t, ok, "WaitWithTimeout should succeed when all wait groups are done before the timeout")
	assert.Less(t, time.Since(start), time.Second, "WaitWithTimeout should return as soon as all wait groups are done")
}

func TestWaitWithTimeoutShouldFailWhenTimeoutExpires(t *testing.T) {
	start := time.Now()
	ok := core.WaitWithTimeout(50*time.Millisecond, startWork(time.Second))
	assert.False(t, ok, "WaitWithTimeout should fail when the timeout expires")
	assert.Less(t, time.Since(start), time.Second, "WaitWithTimeout should return when the timeout expires")
}

func TestWaitWithTimeoutShouldFailWhenOneWaitGroupIsLate(t *testing.T) {
	ok := core.WaitWithTimeout(50*time.Millisecond, startWork(time.Millisecond), startWork(time.Second))
	assert.False(t, ok, "WaitWithTimeout should fail when one of the wait groups is not done before the timeout")
}

func TestWaitWithTimeoutShouldSucceedWithoutWaitGroups(t *testing.T) {
	ok := core.WaitWithTimeout(time.Second)
	assert.True(t, ok, "WaitWithTimeout should succeed when there is no wait group to wait for")
}

func TestWaitWithTimeoutShouldSucceedWithDoneWaitGroups(t *testing.T) {
	var waitGroup sync.WaitGroup

	ok := core.WaitWithTimeout(time.Second, &waitGroup)
	assert.True(t, ok, "WaitWithTimeout should succeed when the wait groups have nothing to wait for")
}
