// Package secret provides versioned AES-256-GCM encryption for sensitive user credentials such as BYOK keys.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

/**
 * Cipher encrypts and decrypts sensitive strings with AES-256-GCM.
 * The AEAD instance is initialized once from the 32-byte master key and never logged.
 */
type Cipher struct {
	gcm     cipher.AEAD
	version string
}

/**
 * Encrypt encrypts plaintext and returns a versioned ciphertext string.
 * Format is "<version>:<base64_nonce>:<base64_ciphertext>" so key rotation can support multiple versions later.
 */
func (c *Cipher) Encrypt(plaintext string) string {
	nonce := make([]byte, c.gcm.NonceSize())
	// Go 1.24+ guarantees crypto/rand.Read never returns an error.
	_, _ = rand.Read(nonce)
	ciphertext := c.gcm.Seal(nil, nonce, []byte(plaintext), nil)
	return fmt.Sprintf("%s:%s:%s", c.version, base64.StdEncoding.EncodeToString(nonce), base64.StdEncoding.EncodeToString(ciphertext))
}

/**
 * NewCipher validates the 32-byte master key and creates a versioned Cipher.
 */
func NewCipher(masterKey []byte, version string) (*Cipher, error) {
	if len(masterKey) != 32 {
		return nil, errors.New("master key must be 32 bytes")
	}
	if strings.TrimSpace(version) == "" {
		return nil, errors.New("key version is required")
	}
	// Validated 32-byte AES-256 keys cannot fail aes.NewCipher or cipher.NewGCM.
	block, _ := aes.NewCipher(masterKey)
	gcm, _ := cipher.NewGCM(block)
	return &Cipher{gcm: gcm, version: version}, nil
}

/**
 * Decrypt validates format/version and decrypts a versioned ciphertext string.
 */
func (c *Cipher) Decrypt(value string) (string, error) {
	parts := strings.SplitN(value, ":", 3)
	if len(parts) != 3 {
		return "", errors.New("invalid ciphertext format")
	}
	if parts[0] != c.version {
		return "", fmt.Errorf("unsupported key version: %s", parts[0])
	}
	nonce, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decode nonce: %w", err)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	plaintext, err := c.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt ciphertext: %w", err)
	}
	return string(plaintext), nil
}
