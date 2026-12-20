package run

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
)

// Zapis hasła: pbkdf2-sha256$iteracje$sól$klucz, sól i klucz w base64 bez dopełnienia. PBKDF2 z HMAC-SHA-256
// według RFC 8018; liczba iteracji jest w zapisie, więc można ją podnieść bez zmiany starych zapisów
// (ADR 0001 pkt 143).
const (
	passwordScheme     = "pbkdf2-sha256"
	passwordIterations = 600_000
	passwordSaltBytes  = 16
	passwordKeyBytes   = 32
	// maxPasswordIterations chroni przed zapisem z bazy, który kazałby liczyć bez końca.
	maxPasswordIterations = 10_000_000
	// passwordSteps: ile kroków limitu zdarzenia kosztuje jedno liczenie skrótu hasła.
	passwordSteps = 10_000
)

// hashPassword oddaje zapis hasła z podaną solą.
func hashPassword(password string, salt []byte, iterations int) (string, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, passwordKeyBytes)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding
	return passwordScheme + "$" + strconv.Itoa(iterations) + "$" + enc.EncodeToString(salt) + "$" + enc.EncodeToString(key), nil
}

// verifyPassword sprawdza hasło z zapisem; zapis w nieznanej postaci nie pasuje do żadnego hasła.
// Porównanie kluczy trwa tyle samo bez względu na to, w którym miejscu się różnią.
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
