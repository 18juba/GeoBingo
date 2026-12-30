package game

import (
	"crypto/sha256"
	"encoding/hex"
)

// ValidToken reports whether a value is one of our 256-bit lowercase hex tokens.
func ValidToken(value string) bool {
	if len(value) != 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// TokenKey is the only form in which a secret token may be stored.
func TokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// PlayerKey turns the browser's anonymous token into a player identifier, or
// returns "" when the browser sent none.
func PlayerKey(token string) string {
	if !ValidToken(token) {
		return ""
	}
	return TokenKey(token)
}
