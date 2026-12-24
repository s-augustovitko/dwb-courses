package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/utils/v2"
	"golang.org/x/crypto/argon2"
)

var errInvalidHash = errors.New("invalid hash")

const (
	dummyPasswordLength = 32

	argonMemoryKiB   = 64 * 1024
	argonIterations  = 1
	argonParallelism = 2
	argonSaltLength  = 16
	argonKeyLength   = 32
)

type hashParams struct {
	memory      uint32
	time        uint32
	parallelism uint8

	saltLength uint32
	keyLength  uint32
}

var defaultHash = hashParams{
	memory:      argonMemoryKiB,
	time:        argonIterations,
	parallelism: argonParallelism,
	saltLength:  argonSaltLength,
	keyLength:   argonKeyLength,
}

// Hasher hashes and checks passwords with Argon2id, running at most
// maxConcurrent hashes at once.
type Hasher struct {
	params hashParams
	slots  chan struct{}
	// dummyHash has no known password. Login compares against it when the
	// email lookup fails, so timing cannot reveal valid emails.
	dummyHash string
}

// NewHasher builds the Hasher with the production Argon2id parameters.
func NewHasher(maxConcurrent int) (*Hasher, error) {
	return newHasher(defaultHash, maxConcurrent)
}

func newHasher(params hashParams, maxConcurrent int) (*Hasher, error) {
	h := &Hasher{
		params:    params,
		slots:     make(chan struct{}, maxConcurrent),
		dummyHash: "",
	}

	dummyHash, err := h.Hash(
		context.Background(),
		utils.GenerateSecureToken(dummyPasswordLength))
	if err != nil {
		return nil, fmt.Errorf("create dummy hash: %w", err)
	}

	h.dummyHash = dummyHash

	return h, nil
}

// Hash returns an Argon2id hash in the PHC string format, for example
// $argon2id$v=19$m=65536,t=1,p=2$c29tZXNhbHQ$RdescudvJCsgt3ub+b+dWRWJTmaaJObG.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	p := h.params

	salt := make([]byte, p.saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key, err := h.idKey(ctx, []byte(password), salt, p)
	if err != nil {
		return "", err
	}

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Key := base64.RawStdEncoding.EncodeToString(key)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		p.memory,
		p.time,
		p.parallelism,
		b64Salt,
		b64Key,
	), nil
}

// Compare reports whether pass matches hash, and an error if the hash is
// invalid (errInvalidHash) or ctx ends before a hash slot is free.
func (h *Hasher) Compare(ctx context.Context, hash, pass string) (bool, error) {
	params, salt, storedKey, err := parseHash(hash)
	if err != nil {
		return false, err
	}

	derivedKey, err := h.idKey(ctx, []byte(pass), salt, params)
	if err != nil {
		return false, err
	}

	return subtle.ConstantTimeCompare(storedKey, derivedKey) == 1, nil
}

// CompareDummy compares pass with the dummy hash, taking as long as Compare
// and failing when it would.
func (h *Hasher) CompareDummy(ctx context.Context, pass string) error {
	_, err := h.Compare(ctx, h.dummyHash, pass)

	return err
}

// idKey is argon2.IDKey behind the concurrency slots; it stops waiting for a
// slot when ctx ends.
func (h *Hasher) idKey(
	ctx context.Context,
	password, salt []byte,
	p hashParams,
) ([]byte, error) {
	select {
	case h.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for a hash slot: %w", ctx.Err())
	}

	defer func() { <-h.slots }()

	return argon2.IDKey(
		password,
		salt,
		p.time,
		p.memory,
		p.parallelism,
		p.keyLength,
	), nil
}

// parseHash reads the parameters, salt and key of a PHC-format Argon2id hash.
func parseHash(hash string) (hashParams, []byte, []byte, error) {
	var params hashParams

	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return params, nil, nil, errInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil ||
		version != argon2.Version {
		return params, nil, nil, errInvalidHash
	}

	params, err := parseParams(parts[3])
	if err != nil {
		return params, nil, nil, err
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil {
		return params, nil, nil, errInvalidHash
	}

	key, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return params, nil, nil, errInvalidHash
	}

	params.keyLength = uint32(len(key)) // #nosec G115 -- a stored hash is short

	return params, salt, key, nil
}

// parseParams reads the "m=65536,t=1,p=2" part of a hash.
func parseParams(part string) (hashParams, error) {
	var params hashParams

	_, err := fmt.Sscanf(
		part,
		"m=%d,t=%d,p=%d",
		&params.memory, &params.time, &params.parallelism)
	if err != nil || params.time < 1 || params.parallelism < 1 {
		return params, errInvalidHash
	}

	return params, nil
}
