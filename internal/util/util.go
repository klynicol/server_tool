package util

import (
	"crypto/rand"
	"encoding/base64"
	"regexp"
)

// SecureRandBase64 returns a URL-safe base64-encoded string of n random bytes.
func SecureRandBase64(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// DomainToDBName converts a domain like "example.com" to a safe database name like "examplecom".
func DomainToDBName(domain string) string {
	re := regexp.MustCompile(`[.-]`)
	return re.ReplaceAllString(domain, "")
}
