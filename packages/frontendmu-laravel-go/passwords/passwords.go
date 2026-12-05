// Package passwords checks the scrypt hashes the Adonis app stored (its
// config/hash.ts: PHC strings like $scrypt$n=16384,r=8,p=1$salt$key) next to
// bcrypt, Laravel Go's own hash. New hashes are bcrypt, from hash.Make; each
// imported scrypt hash is replaced at its owner's next login.
package passwords

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"go.laravel.com/hash"
	"golang.org/x/crypto/scrypt"
)

var b64 = base64.RawStdEncoding

// Check reports whether password matches an Adonis scrypt hash or a bcrypt hash.
func Check(password, hashed string) bool {
	if !strings.HasPrefix(hashed, "$scrypt$") {
		return hash.Check(password, hashed)
	}

	// "", "scrypt", "n=…,r=…,p=…", salt, key
	parts := strings.Split(hashed, "$")
	if len(parts) != 5 {
		return false
	}
	var n, r, p int
	if _, err := fmt.Sscanf(parts[2], "n=%d,r=%d,p=%d", &n, &r, &p); err != nil {
		return false
	}
	salt, err := b64.DecodeString(parts[3])
	if err != nil {
		return false
	}
	want, err := b64.DecodeString(parts[4])
	if err != nil {
		return false
	}
	got, err := scrypt.Key([]byte(password), salt, n, r, p, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// NeedsRehash reports whether a hash that Check accepted should be replaced
// with one from hash.Make: a scrypt hash, or a bcrypt hash with rounds other
// than BCRYPT_ROUNDS. Bcrypt reads only 72 bytes, so a longer password keeps
// its scrypt hash.
func NeedsRehash(ctx context.Context, password, hashed string) bool {
	if len(password) > hash.MaxBytes {
		return false
	}
	return strings.HasPrefix(hashed, "$scrypt$") || hash.NeedsRehash(ctx, hashed)
}
