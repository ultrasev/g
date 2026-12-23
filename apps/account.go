package apps

import (
	"crypto/rand"
	"fmt"
	"math/big"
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

func generatePassword(length int) string {
	all := upper + lower + digits + special
	// ensure at least one of each category
	pw := []byte{
		upper[randomIndex(len(upper))],
		lower[randomIndex(len(lower))],
		digits[randomIndex(len(digits))],
		special[randomIndex(len(special))],
	}
	for i := 4; i < length; i++ {
		pw = append(pw, all[randomIndex(len(all))])
	}
	// shuffle
	for i := len(pw) - 1; i > 0; i-- {
		j, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		pw[i], pw[j.Int64()] = pw[j.Int64()], pw[i]
	}
	return string(pw)
}

func randomIndex(n int) byte {
	idx, _ := rand.Int(rand.Reader, big.NewInt(int64(n)))
	return byte(idx.Int64())
}

func GenerateAccounts() {
	fmt.Println("=== Random Alphanumeric ===")
	fmt.Printf("  8 chars:  %s\n", randomString(alphaNum, 8))
	fmt.Printf(" 16 chars:  %s\n", randomString(alphaNum, 16))
	fmt.Printf(" 32 chars:  %s\n", randomString(alphaNum, 32))

	fmt.Println()
	fmt.Println("=== Random Hex ===")
	fmt.Printf("  8 bytes:  %s\n", randomHexString(8))
	fmt.Printf(" 16 bytes:  %s\n", randomHexString(16))

	fmt.Println()
	fmt.Println("=== Passwords (upper + lower + digits + @*#) ===")
	for i := 0; i < 3; i++ {
		length := 10 + i*3 // 10, 13, 16
		fmt.Printf("  %2d chars:  %s\n", length, generatePassword(length))
	}
}
