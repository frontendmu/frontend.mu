// Package passwords reads and writes the scrypt hashes the Adonis app stores
// (config/hash.ts: PHC strings like $scrypt$n=16384,r=8,p=1$salt$key).
//
// Laravel Go's auth.Attempt and hash.Check only know bcrypt. While both apps
// share one database, new hashes stay scrypt so Adonis can still verify them.
// After cutover, switch Make to hash.Make and let Check upgrade old hashes.
package passwords

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"go.laravel.com/hash"
	"golang.org/x/crypto/scrypt"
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

// Make hashes a password the way the Adonis scrypt driver does.
func Make(password string) (string, error) {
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
