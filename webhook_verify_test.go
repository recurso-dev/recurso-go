package recurso

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func signTestWebhook(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "whsec_test_123"
	payload := []byte(`{"id":"evt_1","type":"invoice.paid"}`)
	sig := signTestWebhook(secret, payload)

	if !VerifyWebhookSignature(secret, payload, sig) {
		t.Fatal("expected valid signature to verify")
	}
	if !VerifyWebhookSignature(secret, payload, strings.ToUpper(sig)) {
		t.Fatal("expected uppercase hex signature to verify")
	}
	if VerifyWebhookSignature(secret, payload, "not-hex") {
		t.Fatal("expected malformed hex signature to fail")
	}
	if VerifyWebhookSignature(secret, []byte(`{"id":"evt_1","type":"invoice.voided"}`), sig) {
		t.Fatal("expected tampered payload to fail")
	}
	if VerifyWebhookSignature("wrong_secret", payload, sig) {
		t.Fatal("expected wrong secret to fail")
	}
	if VerifyWebhookSignature("", payload, sig) || VerifyWebhookSignature(secret, payload, "") {
		t.Fatal("expected empty secret or signature to fail")
	}
}
