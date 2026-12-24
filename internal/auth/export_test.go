package auth

import "testing"

// ErrInvalidHash is errInvalidHash for the tests.
var ErrInvalidHash = errInvalidHash

// NewTestHasher returns a Hasher with cheap Argon2id parameters, so tests
// that hash stay fast.
func NewTestHasher(t *testing.T) *Hasher {
	t.Helper()

	h, err := newHasher(hashParams{
		memory:      64,
		time:        1,
		parallelism: 1,
		saltLength:  argonSaltLength,
		keyLength:   argonKeyLength,
	}, 4)
	if err != nil {
		t.Fatalf("newHasher() error = %v", err)
	}

	return h
}

// HoldAllSlots takes every hash slot of h until the test ends.
func (h *Hasher) HoldAllSlots(t *testing.T) {
	t.Helper()

	for range cap(h.slots) {
		h.slots <- struct{}{}
	}

	t.Cleanup(func() {
		for range cap(h.slots) {
			<-h.slots
		}
	})
}
