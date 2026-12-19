package users

import (
	"crypto/rand"
	"fmt"
)

const tempPasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"

// The value must never be logged.
func NewTemporaryPassword(n int) (string, error) {
	if n < 1 {
		return "", fmt.Errorf("temporary password length must be positive, got %d", n)
	}
	// Larger bytes are discarded: a plain modulo would favour the first characters.
	const limit = 256 - 256%len(tempPasswordAlphabet)

	out := make([]byte, 0, n)
	buf := make([]byte, n*2)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("reading random bytes: %w", err)
		}
		for _, b := range buf {
			if int(b) >= limit {
				continue
			}
			out = append(out, tempPasswordAlphabet[int(b)%len(tempPasswordAlphabet)])
			if len(out) == n {
				break
			}
		}
	}
	return string(out), nil
}
