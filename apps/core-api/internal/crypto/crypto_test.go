package crypto

import (
	"bytes"
	"testing"
	"time"
)

func TestAESGCMRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte("k"), 32)
	plaintext := []byte(`{"snapshot":"clean","owner":"이임대","phone":"010-1234-5678"}`)

	encrypted, err := EncryptAESGCM(key, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM failed: %v", err)
	}
	if bytes.Equal(encrypted, plaintext) {
		t.Fatalf("ciphertext must not equal plaintext")
	}

	decrypted, err := DecryptAESGCM(key, encrypted)
	if err != nil {
		t.Fatalf("DecryptAESGCM failed: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted mismatch: got %q want %q", decrypted, plaintext)
	}

	// Tampering should fail authentication
	tampered := append([]byte(nil), encrypted...)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := DecryptAESGCM(key, tampered); err == nil {
		t.Fatalf("expected error on tampered ciphertext")
	}
}

func TestAESGCMInvalidKey(t *testing.T) {
	if _, err := EncryptAESGCM([]byte("short"), []byte("hello")); err == nil {
		t.Fatalf("expected error for short key")
	}
	if _, err := DecryptAESGCM([]byte("short"), []byte("hello")); err == nil {
		t.Fatalf("expected error for short key")
	}
}

func TestVerifyHMACSHA256(t *testing.T) {
	secret := "dev-registry-webhook-secret"
	ts := "1764595000"
	body := []byte(`{"pnu":"4311425321105210001","dong_ho":"103동 1502호"}`)

	sigHex := ComputeHMACSHA256(secret, ts, body)
	if !VerifyHMACSHA256(secret, ts, body, "sha256="+sigHex) {
		t.Fatalf("expected sha256= prefixed signature to verify")
	}
	if !VerifyHMACSHA256(secret, ts, body, sigHex) {
		t.Fatalf("expected raw hex signature to verify")
	}
	if VerifyHMACSHA256(secret, ts, body, "sha256=deadbeef") {
		t.Fatalf("expected invalid signature to fail")
	}
	if VerifyHMACSHA256("wrong-secret", ts, body, "sha256="+sigHex) {
		t.Fatalf("expected wrong secret to fail")
	}
}

func TestValidateTimestampWindow(t *testing.T) {
	now := time.Unix(1764595000, 0)
	maxSkew := 5 * time.Minute

	if err := ValidateTimestampWindow("1764595000", now, maxSkew); err != nil {
		t.Fatalf("exact timestamp should pass: %v", err)
	}
	if err := ValidateTimestampWindow("1764594700", now, maxSkew); err != nil {
		t.Fatalf("300s ago should pass: %v", err)
	}
	if err := ValidateTimestampWindow("1764594699", now, maxSkew); err == nil {
		t.Fatalf("301s ago should fail")
	}
	if err := ValidateTimestampWindow("1764595301", now, maxSkew); err == nil {
		t.Fatalf("301s in future should fail")
	}
	if err := ValidateTimestampWindow("not-a-number", now, maxSkew); err == nil {
		t.Fatalf("non-numeric timestamp should fail")
	}
}
