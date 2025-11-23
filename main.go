package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
)

const (
	lowercase = "abcdefghijklmnopqrstuvwxyz"
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits    = "0123456789"
	symbols   = "!@#$%^&*()-_=+[]{}|;:,.<>?/"
)

func main() {
	length := flag.Int("length", 16, "Key length")
	lengthShort := flag.Int("L", 16, "Key length (shorthand)")
	flag.Parse()

	// Use whichever flag was set (prefer -L if both are set)
	finalLength := *length
	if flag.Lookup("L").Value.String() != "16" {
		finalLength = *lengthShort
	}

	if finalLength < 8 {
		fmt.Println("Error: Key length must be at least 8 characters")
		os.Exit(1)
	}

	key, err := generateKey(finalLength)
	if err != nil {
		fmt.Printf("Error generating key: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(key)
}

func generateKey(length int) (string, error) {
	// Combine all character sets
	charset := lowercase + uppercase + digits + symbols
	charsetLen := big.NewInt(int64(len(charset)))

	key := make([]byte, length)

	// Generate random characters using crypto/rand (CSPRNG)
	for i := 0; i < length; i++ {
		randomIndex, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		key[i] = charset[randomIndex.Int64()]
	}

	// Ensure key contains at least one character from each category
	if !hasRequiredCharTypes(string(key)) {
		// Regenerate if requirements not met (rare with sufficient length)
		return generateKey(length)
	}

	return string(key), nil
}

func hasRequiredCharTypes(key string) bool {
	hasLower := false
	hasUpper := false
	hasDigit := false
	hasSymbol := false

	for _, char := range key {
		switch {
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= '0' && char <= '9':
			hasDigit = true
		default:
			hasSymbol = true
		}
	}

	return hasLower && hasUpper && hasDigit && hasSymbol
}
