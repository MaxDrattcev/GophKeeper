package crypto

import (
	"bytes"
	"testing"
)

func TestDeriveKeyAndEncryptDecrypt(t *testing.T) {
	key, err := DeriveKey("password", "salt")
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if len(key) != keySize {
		t.Fatalf("expected key size %d, got %d", keySize, len(key))
	}

	plaintext := []byte(`{"secret":"value"}`)
	ciphertext, err := Encrypt(key, plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if bytes.Equal(ciphertext, plaintext) {
		t.Fatal("ciphertext should differ from plaintext")
	}

	decrypted, err := Decrypt(key, ciphertext)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatal("roundtrip mismatch")
	}
}

func TestDeriveKeyEmptyPassword(t *testing.T) {
	if _, err := DeriveKey("", "salt"); err == nil {
		t.Fatal("expected error for empty password")
	}
}

func TestEncryptJSONAndString(t *testing.T) {
	key, err := DeriveKey("pass", "salt")
	if err != nil {
		t.Fatalf("derive: %v", err)
	}

	json := []byte(`{"a":1}`)
	enc, err := EncryptJSON(key, json)
	if err != nil {
		t.Fatalf("encrypt json: %v", err)
	}
	dec, err := DecryptJSON(key, enc)
	if err != nil || !bytes.Equal(dec, json) {
		t.Fatalf("json roundtrip failed: %v", err)
	}

	strEnc, err := EncryptString(key, "hello")
	if err != nil {
		t.Fatalf("encrypt string: %v", err)
	}
	str, err := DecryptString(key, strEnc)
	if err != nil || str != "hello" {
		t.Fatalf("string roundtrip failed")
	}
}

func TestDecryptTooShort(t *testing.T) {
	key, _ := DeriveKey("pass", "salt")
	if _, err := Decrypt(key, []byte("short")); err == nil {
		t.Fatal("expected error for short ciphertext")
	}
}

func TestHashPassword(t *testing.T) {
	h1 := HashPassword("secret")
	h2 := HashPassword("secret")
	h3 := HashPassword("other")
	if h1 != h2 || h1 == h3 {
		t.Fatal("hash password behavior unexpected")
	}
}
