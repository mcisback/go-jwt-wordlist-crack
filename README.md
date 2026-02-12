# go-jwt-wordlist-crack

A fast, lightweight command-line tool for cracking JWT (JSON Web Token) secrets using wordlist-based dictionary attacks. Written in Go with zero external dependencies.

## Features

- Supports HMAC-based JWT algorithms: HS256, HS384, HS512
- Automatic algorithm detection from JWT header
- Fast wordlist-based brute force attack
- Single binary with no external dependencies
- Clear progress output showing tested secrets

## Installation

### From Source

Requires Go 1.20 or later.

```bash
git clone https://github.com/yourusername/go-jwt-wordlist-crack.git
cd go-jwt-wordlist-crack
go build -o jwt-crack main.go
```

### Quick Build

```bash
go build -o jwt-crack .
```

## Usage

```bash
./jwt-crack <wordlist> <jwt_token>
```

### Arguments

| Argument | Description |
|----------|-------------|
| `wordlist` | Path to a text file containing potential secrets (one per line) |
| `jwt_token` | The JWT token to crack |

### Example

```bash
./jwt-crack secrets.txt eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
```

### Sample Output

```
JWT Algorithm: HS256
Testing secrets from: secrets.txt

Testing secret: password
Testing secret: secret
Testing secret: secret123
[+] SECRET FOUND: secret123
[+] Tested 3 secrets
```

## Wordlists

The tool expects a wordlist file with one potential secret per line. You can use:

- Custom wordlists tailored to your target
- Common JWT secret wordlists from SecLists
- Generated wordlists using tools like `crunch`

### Example Wordlist Format

```
password
secret
secret123
mysecretkey
jwt_secret
```

## Supported Algorithms

| Algorithm | Hash Function |
|-----------|---------------|
| HS256 | HMAC-SHA256 |
| HS384 | HMAC-SHA384 |
| HS512 | HMAC-SHA512 |

**Note:** This tool only supports HMAC-based symmetric algorithms. It does not support RSA or ECDSA-based algorithms (RS256, ES256, etc.) as those use asymmetric key pairs.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Secret found successfully |
| 1 | Secret not found, invalid input, or error |

## Legal Disclaimer

This tool is intended for authorized security testing and educational purposes only. Only use this tool on JWT tokens that you own or have explicit permission to test. Unauthorized access to systems or data is illegal.

## License

MIT License
