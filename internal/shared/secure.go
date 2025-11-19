package shared

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"
)

const (
	minByteLength   = 32
	maxByteLength   = 96
	stateByteLength = 32
)

// getRandomByteLength selects a cryptographically random integer between min and max (inclusive).
func getRandomByteLength(min, max int) (int, error) {
	rangeSize := max - min + 1
	maxBig := big.NewInt(int64(rangeSize))

	randVal, err := rand.Int(rand.Reader, maxBig)
	if err != nil {
		return 0, err
	}

	return int(randVal.Int64()) + min, nil
}

// GenerateCodeVerifier creates a cryptographically random string (PKCE code_verifier).
// The string is guaranteed to be between 43 and 128 characters long and use
// only URL-safe characters (A-Z, a-z, 0-9, '-', '_').
func GenerateCodeVerifier() (string, error) {
	byteLength, err := getRandomByteLength(minByteLength, maxByteLength)
	if err != nil {
		return "", fmt.Errorf("failed to get random byte length: %w", err)
	}

	randomBytes := make([]byte, byteLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to read random bytes: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

// GenerateCodeChallenge creates a code challenge from a code verifier.
func GenerateCodeChallenge(verifier string, challengeMethod PkceCodeChallengeMethod) (string, error) {
	switch challengeMethod {
	case PkcePlain:
		return verifier, nil
	case PkceS256:
		hash := sha256.Sum256([]byte(verifier))
		return base64.RawURLEncoding.EncodeToString(hash[:]), nil
	default:
		return "", fmt.Errorf("unsupported challenge method: %s", challengeMethod)
	}
}

// GenerateState creates a cryptographically random string (OAuth 2.0 state).
// This string is used to maintain state between the request and callback to
// prevent CSRF attacks. It uses URL-safe characters.
func GenerateState() (string, error) {
	randomBytes := make([]byte, stateByteLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to read random bytes for state: %w", err)
	}

	state := base64.RawURLEncoding.EncodeToString(randomBytes)

	return state, nil
}
