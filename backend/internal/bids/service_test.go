package bids

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	key := "test-encryption-key-32-bytes!!"
	svc := NewService(nil, key).(*service)

	plaintext := []byte("12345.67")
	encrypted, err := svc.encrypt(plaintext)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	if len(encrypted) == 0 {
		t.Fatal("encrypted data is empty")
	}

	decrypted, err := svc.decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Fatalf("decrypted data mismatch: got %q, want %q", string(decrypted), string(plaintext))
	}
}

func TestEncryptDecryptDifferentCiphertexts(t *testing.T) {
	key := "test-encryption-key-32-bytes!!"
	svc := NewService(nil, key).(*service)

	plaintext := []byte("99999.99")
	enc1, _ := svc.encrypt(plaintext)
	enc2, _ := svc.encrypt(plaintext)

	// AES-GCM with random nonce should produce different ciphertexts
	if string(enc1) == string(enc2) {
		t.Fatal("two encryptions of same plaintext should differ (random nonce)")
	}

	// Both should decrypt to same value
	dec1, _ := svc.decrypt(enc1)
	dec2, _ := svc.decrypt(enc2)
	if string(dec1) != string(dec2) {
		t.Fatal("decrypted values should match")
	}
}

func TestEncryptWithoutKey(t *testing.T) {
	svc := NewService(nil, "").(*service)

	_, err := svc.encrypt([]byte("test"))
	if err == nil {
		t.Fatal("expected error when encrypting without key")
	}
}

func TestNewServiceKeyPadding(t *testing.T) {
	// Short key should be padded to 32 bytes
	svc := NewService(nil, "short").(*service)
	if len(svc.encryptionKey) != 32 {
		t.Fatalf("expected key length 32, got %d", len(svc.encryptionKey))
	}

	// Long key should be truncated to 32 bytes
	svc2 := NewService(nil, "this-is-a-very-long-key-that-exceeds-32-bytes-limit").(*service)
	if len(svc2.encryptionKey) != 32 {
		t.Fatalf("expected key length 32, got %d", len(svc2.encryptionKey))
	}
}
