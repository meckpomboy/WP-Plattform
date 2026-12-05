// Package crypto encrypts secrets before they are stored in SQLite.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	keySize    = 32
	keyVersion = 1
)

// Box seals and opens values with AES-256-GCM.
type Box struct{ aead cipher.AEAD }

// AAD binds a ciphertext to one table, column and record.
func AAD(table, column string, id int64) []byte {
	return []byte(table + "|" + column + "|" + strconv.FormatInt(id, 10))
}

// New builds a Box from a 32 byte key.
func New(key []byte) (*Box, error) {
	if len(key) != keySize {
		return nil, fmt.Errorf("key must be %d bytes, got %d", keySize, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// LoadKey reads the master key. It never creates one.
func LoadKey(path string) (*Box, error) {
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read master key: %w", err)
	}
	return New(key)
}

// CreateKey writes a new random key and fails if the file already exists.
func CreateKey(path string) error {
	key := make([]byte, keySize)
	rand.Read(key)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create master key: %w", err)
	}
	_, err = f.Write(key)
	return errors.Join(err, f.Close())
}

// Seal returns version byte, nonce and ciphertext.
func (b *Box) Seal(plain, aad []byte) []byte {
	out := make([]byte, 1+b.aead.NonceSize())
	out[0] = keyVersion
	rand.Read(out[1:])
	return b.aead.Seal(out, out[1:], plain, aad)
}

// Open decrypts a value produced by Seal with the same aad.
func (b *Box) Open(sealed, aad []byte) ([]byte, error) {
	n := 1 + b.aead.NonceSize()
	if len(sealed) < n || sealed[0] != keyVersion {
		return nil, errors.New("unknown ciphertext format")
	}
	return b.aead.Open(nil, sealed[1:n], sealed[n:], aad)
}
