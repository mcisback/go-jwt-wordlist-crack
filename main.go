package main

import (
	"bufio"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"hash"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <wordlist> <jwt_token>\n", os.Args[0])
		os.Exit(1)
	}

	wordlistPath := os.Args[1]
	jwtToken := os.Args[2]

	// Parse JWT
	parts := strings.Split(jwtToken, ".")
	if len(parts) != 3 {
		fmt.Fprintln(os.Stderr, "Error: Invalid JWT format (expected 3 parts separated by '.')")
		os.Exit(1)
	}

	header := parts[0]
	payload := parts[1]
	signature := parts[2]

	// Decode header to determine algorithm
	headerJSON, err := base64URLDecode(header)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding header: %v\n", err)
		os.Exit(1)
	}

	alg := extractAlgorithm(string(headerJSON))
	if alg == "" {
		fmt.Fprintln(os.Stderr, "Error: Could not determine algorithm from header")
		os.Exit(1)
	}

	fmt.Printf("JWT Algorithm: %s\n", alg)
	fmt.Printf("Testing secrets from: %s\n\n", wordlistPath)

	// Open wordlist
	file, err := os.Open(wordlistPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening wordlist: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	signingInput := header + "." + payload
	targetSig, err := base64URLDecode(signature)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding signature: %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(file)
	count := 0

	for scanner.Scan() {
		secret := scanner.Text()
		count++

		computedSig, err := signHMAC(alg, signingInput, secret)
		if err != nil {
			continue
		}

		fmt.Println("Testing secret:", secret)

		if hmac.Equal(computedSig, targetSig) {
			fmt.Printf("[+] SECRET FOUND: %s\n", secret)
			fmt.Printf("[+] Tested %d secrets\n", count)
			os.Exit(0)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading wordlist: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[-] Secret not found. Tested %d secrets.\n", count)
	os.Exit(1)
}

func base64URLDecode(s string) ([]byte, error) {
	// Add padding if necessary
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.URLEncoding.DecodeString(s)
}

func extractAlgorithm(headerJSON string) string {
	// Simple extraction without importing JSON package
	// Looking for "alg":"HS256" pattern
	algIndex := strings.Index(headerJSON, `"alg"`)
	if algIndex == -1 {
		return ""
	}

	// Find the value after "alg":
	rest := headerJSON[algIndex+5:]
	colonIndex := strings.Index(rest, ":")
	if colonIndex == -1 {
		return ""
	}

	rest = rest[colonIndex+1:]
	// Skip whitespace and opening quote
	rest = strings.TrimLeft(rest, " \t\n\r")
	if len(rest) == 0 || rest[0] != '"' {
		return ""
	}
	rest = rest[1:]

	// Find closing quote
	endQuote := strings.Index(rest, `"`)
	if endQuote == -1 {
		return ""
	}

	return rest[:endQuote]
}

func signHMAC(alg, input, secret string) ([]byte, error) {
	var h func() hash.Hash

	switch alg {
	case "HS256":
		h = sha256.New
	case "HS384":
		h = sha512.New384
	case "HS512":
		h = sha512.New
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", alg)
	}

	mac := hmac.New(h, []byte(secret))
	mac.Write([]byte(input))
	return mac.Sum(nil), nil
}
