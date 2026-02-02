package helper

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := sha256.Sum256(append(salt, []byte(password)...))
	saltEncoded := base64.RawStdEncoding.EncodeToString(salt)
	return saltEncoded + "$" + hex.EncodeToString(hash[:]), nil
}

func VerifyPassword(hashedPassword, password string) bool {
	parts := strings.Split(hashedPassword, "$")
	if len(parts) != 2 {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}

	expectedHash, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}

	actual := sha256.Sum256(append(salt, []byte(password)...))

	if len(expectedHash) != len(actual) {
		return false
	}

	return subtle.ConstantTimeCompare(expectedHash, actual[:]) == 1
}
