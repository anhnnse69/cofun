package secret

import (
	"encoding/base64"
	"strings"
	"testing"
)

/**
 * TestCipherRoundTripAndErrors verifies AES-256-GCM encryption, decryption, and validation guards.
 */
func TestCipherRoundTripAndErrors(t *testing.T) {
	t.Parallel()
	if _, err := NewCipher([]byte("short"), "v1"); err == nil {
		t.Fatalf("expected error for invalid key length")
	}
	if _, err := NewCipher(make([]byte, 32), " "); err == nil {
		t.Fatalf("expected error for empty key version")
	}
	c, err := NewCipher(make([]byte, 32), "v1")
	if err != nil {
		t.Fatalf("NewCipher failed: %v", err)
	}
	enc := c.Encrypt("api-key-123")
	if !strings.HasPrefix(enc, "v1:") {
		t.Fatalf("expected v1 prefix, got %q", enc)
	}
	dec, err := c.Decrypt(enc)
	if err != nil || dec != "api-key-123" {
		t.Fatalf("Decrypt failed: got %q err=%v", dec, err)
	}
	bad := []string{
		"invalid",
		"v2:abc:def",
		"v1:!!!:" + base64.StdEncoding.EncodeToString([]byte("x")),
		"v1:" + base64.StdEncoding.EncodeToString(make([]byte, 12)) + ":!!!",
		"v1:" + base64.StdEncoding.EncodeToString(make([]byte, 12)) + ":" + base64.StdEncoding.EncodeToString([]byte("tampered")),
	}
	for _, item := range bad {
		if _, err := c.Decrypt(item); err == nil {
			t.Errorf("expected Decrypt to fail for %q", item)
		}
	}
}
