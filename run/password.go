package run

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
)

// The notation of a password hash: pbkdf2-sha256$iterations$salt$key, salt and key in base64 without padding. PBKDF2
// with HMAC-SHA-256 according to RFC 8018; the number of iterations is in the notation, so it can be raised without
// changing old hashes (ADR 0001 point 143).
const (
	passwordScheme     = "pbkdf2-sha256"
	passwordIterations = 600_000
	passwordSaltBytes  = 16
	passwordKeyBytes   = 32
	// maxPasswordIterations protects against a hash from the database that would make the machine compute without end.
	maxPasswordIterations = 10_000_000
	// passwordSteps: how many steps of the event's limit one computation of a password hash costs.
	passwordSteps = 10_000
)

// hashPassword gives the hash of a password with the given salt.
func hashPassword(password string, salt []byte, iterations int) (string, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, passwordKeyBytes)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding
	return passwordScheme + "$" + strconv.Itoa(iterations) + "$" + enc.EncodeToString(salt) + "$" + enc.EncodeToString(key), nil
}

// verifyPassword checks a password against a hash; a hash in an unknown form matches no password. Comparing the keys
// takes the same time wherever they differ.
func verifyPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != passwordScheme {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 || iterations > maxPasswordIterations {
		return false
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := enc.DecodeString(parts[3])
	if err != nil || len(want) == 0 || len(want) > 1024 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}
