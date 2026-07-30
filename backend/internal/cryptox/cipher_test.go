package cryptox

import "testing"

func TestCipherRoundTripAndTamperDetection(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	cipher, err := New(key)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	encoded, err := cipher.Encrypt("account@example.com:secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	plain, err := cipher.Decrypt(encoded)
	if err != nil || plain != "account@example.com:secret" {
		t.Fatalf("Decrypt = %q, %v", plain, err)
	}
	tampered := encoded[:len(encoded)-1] + "A"
	if _, err := cipher.Decrypt(tampered); err == nil {
		t.Fatal("篡改密文应校验失败")
	}
}
