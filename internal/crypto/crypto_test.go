package crypto

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestSealOpen(t *testing.T) {
	box, err := New(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	aad := AAD("users", "totp_secret_enc", 1)
	sealed := box.Seal([]byte("secret"), aad)
	if bytes.Equal(sealed, box.Seal([]byte("secret"), aad)) {
		t.Fatal("nonce reused")
	}
	if plain, err := box.Open(sealed, aad); err != nil || string(plain) != "secret" {
		t.Fatalf("open: %q %v", plain, err)
	}
	if _, err := box.Open(sealed, AAD("users", "totp_secret_enc", 2)); err == nil {
		t.Fatal("ciphertext accepted for another record")
	}
}

func TestKeyFileIsNeverOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.key")
	if _, err := LoadKey(path); err == nil {
		t.Fatal("missing key must fail")
	}
	if err := CreateKey(path); err != nil {
		t.Fatal(err)
	}
	if err := CreateKey(path); err == nil {
		t.Fatal("existing key was overwritten")
	}
}
