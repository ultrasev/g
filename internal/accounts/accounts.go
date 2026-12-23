// Package accounts generates random credentials.
package accounts

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

const (
	alphaNum = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	hexChars = "0123456789abcdef"
	upper    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lower    = "abcdefghijklmnopqrstuvwxyz"
	digits   = "0123456789"
	special  = "@*#"
)

func randomString(charset string, length int) string {
	b := make([]byte, length)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return string(b)
}

func randomHexString(byteLen int) string {
	b := make([]byte, byteLen)
	_, _ = rand.Read(b)
	result := make([]byte, byteLen*2)
	for i := range b {
		result[i*2] = hexChars[b[i]>>4]
		result[i*2+1] = hexChars[b[i]&0x0f]
	}
	return string(result)
}

// generatePassword returns a password of at least 4 characters containing
// at least one upper, lower, digit and special character, shuffled.
func generatePassword(length int) string {
	all := upper + lower + digits + special
	if length < 4 {
		length = 4
	}
	pw := make([]byte, 0, length)
	pw = append(pw,
		upper[randomInt(len(upper))],
		lower[randomInt(len(lower))],
		digits[randomInt(len(digits))],
		special[randomInt(len(special))],
	)
	for len(pw) < length {
		pw = append(pw, all[randomInt(len(all))])
	}
	for i := len(pw) - 1; i > 0; i-- {
		j := randomInt(i + 1)
		pw[i], pw[j] = pw[j], pw[i]
	}
	return string(pw)
}

func randomInt(n int) int {
	idx, _ := rand.Int(rand.Reader, big.NewInt(int64(n)))
	return int(idx.Int64())
}

// Report renders the standard credential sample: alphanumerics, hex strings
// and passwords of increasing length.
func Report() string {
	var b strings.Builder
	fmt.Fprintln(&b, "=== Random Alphanumeric ===")
	fmt.Fprintf(&b, "  8 chars:  %s\n", randomString(alphaNum, 8))
	fmt.Fprintf(&b, " 16 chars:  %s\n", randomString(alphaNum, 16))
	fmt.Fprintf(&b, " 32 chars:  %s\n", randomString(alphaNum, 32))

	fmt.Fprintf(&b, "\n=== Random Hex ===\n")
	fmt.Fprintf(&b, "  8 bytes:  %s\n", randomHexString(8))
	fmt.Fprintf(&b, " 16 bytes:  %s\n", randomHexString(16))

	fmt.Fprintf(&b, "\n=== Passwords (upper + lower + digits + @*#) ===\n")
	for i := 0; i < 3; i++ {
		length := 10 + i*3 // 10, 13, 16
		fmt.Fprintf(&b, "  %2d chars:  %s\n", length, generatePassword(length))
	}
	return b.String()
}
