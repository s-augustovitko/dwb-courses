package api_test

import (
	"runtime"
	"testing"

	"dwb-courses/internal/api"
)

const orderKey = "order-1"

func TestKeyedLockSerializesTheSameKey(t *testing.T) {
	t.Parallel()

	locks := api.NewKeyedLock()
	release := locks.Lock(orderKey)

	acquired := make(chan func())

	go func() { acquired <- locks.Lock(orderKey) }()

	// Wait until the second caller is queued on the key.
	for locks.Waiting(orderKey) != 2 {
		runtime.Gosched()
	}

	select {
	case <-acquired:
		t.Fatalf("second Lock(%s) acquired while the first holds it", orderKey)
	default:
	}

	release()
	(<-acquired)()

	if got := locks.Waiting(orderKey); got != 0 {
		t.Errorf("Waiting(%s) after both released = %d, want 0", orderKey, got)
	}
}

func TestKeyedLockLetsOtherKeysThrough(t *testing.T) {
	t.Parallel()

	locks := api.NewKeyedLock()
	releaseFirst := locks.Lock(orderKey)

	releaseSecond := locks.Lock("order-2")
	releaseSecond()
	releaseFirst()

	for _, key := range []string{orderKey, "order-2"} {
		if got := locks.Waiting(key); got != 0 {
			t.Errorf("Waiting(%s) after release = %d, want 0", key, got)
		}
	}
}
