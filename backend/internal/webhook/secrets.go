package webhook

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

// SecretBox encrypts endpoint HMAC keys for storage. The caller must resolve
// KeyMaterial from the deployment's secret manager; this key is never stored
// alongside the endpoint row.
type SecretBox struct{ aead cipher.AEAD }

func NewSecretBox(keyMaterial []byte) (*SecretBox, error) {
	if len(keyMaterial) != 32 {
		return nil, errors.New("webhook encryption key must be exactly 32 bytes")
	}
	block, err := aes.NewCipher(keyMaterial)
	if err != nil {
		return nil, errors.New("webhook encryption key is invalid")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errors.New("webhook encryption is unavailable")
	}
	return &SecretBox{aead: aead}, nil
}

func (b *SecretBox) Seal(endpointID string, secret []byte) ([]byte, error) {
	if b == nil || b.aead == nil || endpointID == "" || len(secret) < 32 {
		return nil, errors.New("webhook secret cannot be encrypted")
	}
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, errors.New("webhook secret encryption failed")
	}
	return b.aead.Seal(nonce, nonce, secret, []byte("zed-auth:webhook:"+endpointID)), nil
}

func (b *SecretBox) Open(endpointID string, ciphertext []byte) ([]byte, error) {
	if b == nil || b.aead == nil || endpointID == "" || len(ciphertext) < b.aead.NonceSize()+b.aead.Overhead() {
		return nil, errors.New("webhook secret cannot be decrypted")
	}
	nonce, sealed := ciphertext[:b.aead.NonceSize()], ciphertext[b.aead.NonceSize():]
	secret, err := b.aead.Open(nil, nonce, sealed, []byte("zed-auth:webhook:"+endpointID))
	if err != nil {
		return nil, errors.New("webhook secret cannot be decrypted")
	}
	return secret, nil
}
