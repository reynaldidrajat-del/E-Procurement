package security

import (
	"testing"
)

func TestNewEncryptor_ValidKey(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	enc, err := NewEncryptor(key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if enc == nil {
		t.Fatal("expected non-nil encryptor")
	}
}

func TestNewEncryptor_InvalidKeyLength(t *testing.T) {
	tests := []struct {
		name    string
		keyLen  int
	}{
		{"too short (16)", 16},
		{"too short (24)", 24},
		{"too long (64)", 64},
		{"empty", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := make([]byte, tt.keyLen)
			_, err := NewEncryptor(key)
			if err != ErrInvalidKey {
				t.Errorf("expected ErrInvalidKey, got %v", err)
			}
		})
	}
}

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	enc, err := NewEncryptor(key)
	if err != nil {
		t.Fatalf("failed to create encryptor: %v", err)
	}

	testCases := []struct {
		name      string
		plaintext string
	}{
		{"bank account", "1234567890123456"},
		{"NPWP", "12.345.678.9-012.345"},
		{"API key", "sk_live_abc123def456ghi789"},
		{"empty string", ""},
		{"unicode", "PT Maju Jaya Sentosa 日本語"},
		{"special chars", "p@$$w0rd!#%^&*()"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ciphertext, err := enc.EncryptString(tc.plaintext)
			if err != nil {
				t.Fatalf("encrypt failed: %v", err)
			}

			if ciphertext == tc.plaintext {
				t.Error("ciphertext should not equal plaintext")
			}

			decrypted, err := enc.DecryptString(ciphertext)
			if err != nil {
				t.Fatalf("decrypt failed: %v", err)
			}

			if decrypted != tc.plaintext {
				t.Errorf("expected '%s', got '%s'", tc.plaintext, decrypted)
			}
		})
	}
}

func TestEncrypt_ProducesDifferentCiphertexts(t *testing.T) {
	key, _ := GenerateKey()
	enc, _ := NewEncryptor(key)

	plaintext := "same-input-data"
	ct1, _ := enc.EncryptString(plaintext)
	ct2, _ := enc.EncryptString(plaintext)

	if ct1 == ct2 {
		t.Error("encrypting same plaintext should produce different ciphertexts (random nonce)")
	}
}

func TestDecrypt_WrongKey(t *testing.T) {
	key1, _ := GenerateKey()
	key2, _ := GenerateKey()

	enc1, _ := NewEncryptor(key1)
	enc2, _ := NewEncryptor(key2)

	ciphertext, _ := enc1.EncryptString("secret data")

	_, err := enc2.DecryptString(ciphertext)
	if err == nil {
		t.Error("expected error when decrypting with wrong key")
	}
}

func TestDecrypt_InvalidCiphertext(t *testing.T) {
	key, _ := GenerateKey()
	enc, _ := NewEncryptor(key)

	_, err := enc.DecryptString("not-valid-base64!!!")
	if err == nil {
		t.Error("expected error for invalid base64")
	}

	_, err = enc.DecryptString("aGVsbG8=") // valid base64 but too short
	if err == nil {
		t.Error("expected error for too-short ciphertext")
	}
}

func TestNewEncryptorFromBase64(t *testing.T) {
	keyBase64, err := GenerateKeyBase64()
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	enc, err := NewEncryptorFromBase64(keyBase64)
	if err != nil {
		t.Fatalf("failed to create encryptor from base64: %v", err)
	}

	// Verify it works
	ct, err := enc.EncryptString("test")
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	pt, err := enc.DecryptString(ct)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}

	if pt != "test" {
		t.Errorf("expected 'test', got '%s'", pt)
	}
}

func TestGenerateKey(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	if len(key) != 32 {
		t.Errorf("expected 32-byte key, got %d bytes", len(key))
	}

	// Verify randomness (two keys should differ)
	key2, _ := GenerateKey()
	same := true
	for i := range key {
		if key[i] != key2[i] {
			same = false
			break
		}
	}
	if same {
		t.Error("two generated keys should not be identical")
	}
}

func TestMaskSensitiveData(t *testing.T) {
	tests := []struct {
		input        string
		visibleChars int
		expected     string
	}{
		{"1234567890", 4, "******7890"},
		{"123", 4, "***"},
		{"abcdef", 2, "****ef"},
		{"", 4, ""},
	}

	for _, tt := range tests {
		got := MaskSensitiveData(tt.input, tt.visibleChars)
		if got != tt.expected {
			t.Errorf("MaskSensitiveData(%q, %d): expected %q, got %q",
				tt.input, tt.visibleChars, tt.expected, got)
		}
	}
}
