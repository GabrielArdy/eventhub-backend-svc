// Package security implements auth-service's cryptographic ports:
// PasswordHasher (argon2id) and TokenSigner (RS256 JWT) —
// 11-security-architecture.md §1.
package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

// argon2id parameters — chosen over bcrypt for better resistance to
// GPU-based cracking at equivalent tuning cost (11-security-architecture.md
// §1). Values follow the OWASP-recommended baseline for interactive login.
const (
	argonTime    = 1
	argonMemory  = 64 * 1024 // 64 MiB
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

type PasswordHasher struct{}

var _ port.PasswordHasher = PasswordHasher{}

func NewPasswordHasher() PasswordHasher { return PasswordHasher{} }

// Hash produces a self-describing encoded hash string
// ($argon2id$v=19$m=...,t=...,p=...$salt$hash) — every parameter needed to
// verify travels with the hash, so tuning can change over time without
// invalidating already-stored hashes.
func (PasswordHasher) Hash(raw string) (domain.PasswordHash, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return domain.PasswordHash{}, err
	}
	hash := argon2.IDKey([]byte(raw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	return domain.NewPasswordHash(encoded), nil
}

// Verify recomputes the hash with the stored parameters/salt and compares
// in constant time — never a plain `==` on the derived key.
func (PasswordHasher) Verify(hash domain.PasswordHash, raw string) bool {
	params, salt, key, err := decodeHash(hash.String())
	if err != nil {
		return false
	}
	candidate := argon2.IDKey([]byte(raw), salt, params.time, params.memory, params.threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(candidate, key) == 1
}

type argonParams struct {
	memory  uint32
	time    uint32
	threads uint8
}

func decodeHash(encoded string) (argonParams, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return argonParams{}, nil, nil, errors.New("security: invalid hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return argonParams{}, nil, nil, err
	}
	var p argonParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.time, &p.threads); err != nil {
		return argonParams{}, nil, nil, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return argonParams{}, nil, nil, err
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return argonParams{}, nil, nil, err
	}
	return p, salt, key, nil
}
