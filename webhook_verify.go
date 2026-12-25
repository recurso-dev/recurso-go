package recurso

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// WebhookSignatureHeader is the HTTP header carrying the lowercase hex
// HMAC-SHA256 signature computed over the raw webhook request body.
const WebhookSignatureHeader = "X-Recurso-Signature"

// VerifyWebhookSignature verifies an inbound Recurso webhook signature using
// constant-time comparison against the lowercase hex HMAC-SHA256 digest of the
// raw payload bytes. Returns false if secret or signature is empty or malformed.
func VerifyWebhookSignature(secret string, payload []byte, signature string) bool {
	sig := strings.TrimSpace(signature)
	if secret == "" || sig == "" {
		return false
	}
	got, err := hex.DecodeString(sig)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	want := mac.Sum(nil)
	return subtle.ConstantTimeCompare(got, want) == 1
}
