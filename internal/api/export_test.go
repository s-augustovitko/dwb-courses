package api

// Waiting returns how many callers hold or wait for key.
func (k *KeyedLock) Waiting(key string) int {
	k.mu.Lock()
	defer k.mu.Unlock()

	if entry, found := k.entries[key]; found {
		return entry.users
	}

	return 0
}

// ClientKeyFromIP is clientKey for the tests.
var ClientKeyFromIP = clientKey
