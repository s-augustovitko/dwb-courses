package main

import (
	"fmt"
	"testing"

	"dwb-courses/internal/config"
)

func TestNewStorageKeepsEntriesWithinItsMemoryBudget(t *testing.T) {
	t.Parallel()

	const maxCostBytes = 32 << 20

	var cfg config.Config

	cfg.Service.CacheMaxBytes = maxCostBytes
	storage := newStorage(&cfg)

	t.Cleanup(func() { _ = storage.Close() })

	const written = 200_000

	maxEntries := maxCostBytes / cacheEntryCostByte
	value := make([]byte, cacheEntryCostByte/2)

	kept := 0

	for i := range written {
		key := fmt.Sprintf("session:%d", i)
		if err := storage.Set(key, value, 0); err != nil {
			t.Fatalf("Set(%s) error = %v", key, err)
		}
	}

	for i := range written {
		got, err := storage.Get(fmt.Sprintf("session:%d", i))
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if got != nil {
			kept++
		}
	}

	if kept == 0 || kept > maxEntries {
		t.Errorf("kept %d of %d entries, want 1..%d", kept, written, maxEntries)
	}
}
