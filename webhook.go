package mono

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// ComputeWebhookSignature computes the HMAC-SHA256 hex signature of a raw
// webhook payload using the shared webhook secret.
func ComputeWebhookSignature(rawBody []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature verifies a Mono webhook delivery.
//
// rawBody is the raw request body (read before any decoding), secret is
// your webhook secret and signature is the value of the
// `mono-webhook-secret` header on the webhook request. The comparison is
// constant-time and case-insensitive with respect to hex encoding.
func VerifyWebhookSignature(rawBody []byte, secret, signature string) bool {
	if signature == "" {
		return false
	}
	expected := ComputeWebhookSignature(rawBody, secret)
	return hmac.Equal(
		[]byte(strings.ToLower(expected)),
		[]byte(strings.ToLower(signature)),
	)
}
