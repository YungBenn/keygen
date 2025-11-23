# Key Generator

A secure, cryptographically-strong key generator written in Go using CSPRNG (Cryptographically Secure Pseudo-Random Number Generator).

## Features

-   **Cryptographically Secure**: Uses Go's `crypto/rand` package for true randomness
-   **Customizable Length**: Generate keys of any length (minimum 8 characters)
-   **Character Diversity**: Includes lowercase, uppercase, digits, and symbols
-   **Simple CLI**: Easy-to-use command-line interface with shorthand flags
-   **Validation**: Ensures keys contain at least one character from each category

## Installation

### Prerequisites

-   Go 1.16 or higher

### Build from Source

```bash
# Clone the repository
git clone https://github.com/YungBenn/keygen
cd keygen

# Build the binary
go build -o keygen main.go

# Install to system PATH (macOS/Linux)
sudo mv keygen /usr/local/bin/

# Verify installation
which keygen
```

### Using Go Install

```bash
go install
```

This will install the binary to `$GOPATH/bin` (usually `~/go/bin`). Make sure this directory is in your PATH.

## Usage

### Basic Usage

```bash
# Generate a 16-character key (default)
keygen

# Generate a key with custom length
keygen -length 24

# Using shorthand flag
keygen -L 32
```

### Examples

```bash
$ keygen
K8}z@mQx#pL4vN2r

$ keygen -L 24
aB3$xY9*mN2@pQ7&sT5!wZ1%

$ keygen -length 12
vP4@nR8*jK2$
```

### Command-Line Options

| Flag      | Shorthand | Default | Description                             |
| --------- | --------- | ------- | --------------------------------------- |
| `-length` | `-L`      | 16      | Length of the generated key (minimum 8) |

## Security

This key generator uses the following security best practices:

1. **CSPRNG**: Utilizes `crypto/rand.Reader`, Go's cryptographically secure random number generator
2. **No Modulo Bias**: Uses `rand.Int()` with `big.Int` to ensure uniform distribution
3. **Character Requirements**: Guarantees at least one character from each category (lowercase, uppercase, digit, symbol)
4. **Sufficient Entropy**: Default 16-character keys provide ~95 bits of entropy

## Character Sets

The generator uses the following character sets:

-   **Lowercase**: a-z (26 characters)
-   **Uppercase**: A-Z (26 characters)
-   **Digits**: 0-9 (10 characters)
-   **Symbols**: !@#$%^&\*()-\_=+[]{}|;:,.<>?/ (30 characters)

**Total**: 92 possible characters per position

## Platform Support

-   ✅ macOS (Intel & Apple Silicon)
-   ✅ Linux
-   ✅ Windows
-   ✅ BSD

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is open source and available under the [MIT License](LICENSE).

## Author

Created with security and simplicity in mind.

## Acknowledgments

Built using Go's excellent `crypto/rand` package, which provides cryptographically secure random numbers suitable for security-sensitive applications.
