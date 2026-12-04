// Package passwords reads and writes the scrypt hashes the Adonis app stores
// (config/hash.ts: PHC strings like $scrypt$n=16384,r=8,p=1$salt$key), and
// bcrypt, Laravel Go's own hash.
//
// New hashes stay scrypt while Adonis may still serve this database, since
// Adonis can't check bcrypt. PASSWORD_HASHER=bcrypt switches to bcrypt: new
// passwords use it, and each scrypt hash is replaced at its owner's next login.
package passwords

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"go.laravel.com/hash"
	"golang.org/x/crypto/scrypt"

	"app/services"
)

// The Adonis scrypt driver's settings.
const (
	cost        = 16384
	blockSize   = 8
	parallelism = 1
	saltSize    = 16
	keySize     = 64
)

var b64 = base64.RawStdEncoding

// Make hashes a password with bcrypt under PASSWORD_HASHER=bcrypt, else the
// way the Adonis scrypt driver does.
func Make(ctx context.Context, password string) (string, error) {
	if services.From(ctx).Bcrypt {
		return hash.Make(ctx, password)
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := scrypt.Key([]byte(password), salt, cost, blockSize, parallelism, keySize)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$scrypt$n=%d,r=%d,p=%d$%s$%s", cost, blockSize, parallelism, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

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
// with a fresh one from Make: under PASSWORD_HASHER=bcrypt, a scrypt hash or a
// bcrypt hash with rounds other than BCRYPT_ROUNDS. Bcrypt reads only 72
// bytes, so a longer password keeps its scrypt hash.
func NeedsRehash(ctx context.Context, password, hashed string) bool {
	if !services.From(ctx).Bcrypt || len(password) > hash.MaxBytes {
		return false
	}
	return strings.HasPrefix(hashed, "$scrypt$") || hash.NeedsRehash(ctx, hashed)
}
