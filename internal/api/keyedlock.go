package api

import "sync"

// KeyedLock serializes work per key (an order, a session token) without
// blocking other keys.
type KeyedLock struct {
	mu      sync.Mutex
	entries map[string]*lockEntry
}

type lockEntry struct {
	mu    sync.Mutex
	users int
}

// NewKeyedLock returns a lock with no keys held.
func NewKeyedLock() *KeyedLock {
	return &KeyedLock{mu: sync.Mutex{}, entries: map[string]*lockEntry{}}
}

// Lock blocks until the key is free and returns the function that releases it;
// unused entries are dropped.
func (k *KeyedLock) Lock(key string) func() {
	k.mu.Lock()

	entry, found := k.entries[key]
	if !found {
		entry = &lockEntry{mu: sync.Mutex{}, users: 0}
		k.entries[key] = entry
	}

	entry.users++
	k.mu.Unlock()

	entry.mu.Lock()

	return func() {
		entry.mu.Unlock()

		k.mu.Lock()
		defer k.mu.Unlock()

		entry.users--
		if entry.users == 0 {
			delete(k.entries, key)
		}
	}
}
