package webhook

import (
	"bytes"
	"testing"
)

func TestSecretBoxBindsCiphertextToEndpoint(t *testing.T) {
	box, err := NewSecretBox(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	secret := bytes.Repeat([]byte{0xa7}, 32)
	ciphertext, err := box.Seal("endpoint-a", secret)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ciphertext, secret) {
		t.Fatal("ciphertext contains the signing secret")
	}
	plain, err := box.Open("endpoint-a", ciphertext)
	if err != nil || !bytes.Equal(plain, secret) {
		t.Fatalf("Open = (%x, %v)", plain, err)
	}
	if _, err := box.Open("endpoint-b", ciphertext); err == nil {
		t.Fatal("ciphertext was accepted for a different endpoint")
	}
}

func TestSecretBoxRefusesMissingOrWeakKey(t *testing.T) {
	for _, key := range [][]byte{nil, bytes.Repeat([]byte{'k'}, 31), bytes.Repeat([]byte{'k'}, 33)} {
		if _, err := NewSecretBox(key); err == nil {
			t.Fatalf("NewSecretBox accepted key length %d", len(key))
		}
	}
	box, _ := NewSecretBox(bytes.Repeat([]byte{'k'}, 32))
	if _, err := box.Seal("endpoint", []byte("too short")); err == nil {
		t.Fatal("Seal accepted a low-entropy signing secret")
	}
}
