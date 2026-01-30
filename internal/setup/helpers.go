package setup

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func generateSHA(l int) (string, error) {
	randomBytes := make([]byte, l)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", fmt.Errorf("failed to read random bytes: %w", err)
	}
	hashBytes := sha256.Sum256(randomBytes)
	return hex.EncodeToString(hashBytes[:])[:40], nil
}
