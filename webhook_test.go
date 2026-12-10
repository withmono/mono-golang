package mono

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func sign(t *testing.T, body, secret string) string {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(body))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignatureValid(t *testing.T) {
	body := `{"event":"payment.completed","data":{"reference":"ref-1"}}`
	sig := sign(t, body, "whsec_test")
	if !VerifyWebhookSignature([]byte(body), "whsec_test", sig) {
		t.Error("valid signature rejected")
	}
}

func TestVerifyWebhookSignatureInvalid(t *testing.T) {
	body := `{"event":"payment.completed"}`
	if VerifyWebhookSignature([]byte(body), "whsec_test", "deadbeef") {
		t.Error("invalid signature accepted")
	}
	if VerifyWebhookSignature([]byte(body), "wrong-secret", sign(t, body, "whsec_test")) {
		t.Error("signature from a different secret accepted")
	}
}

func TestVerifyWebhookSignatureEmpty(t *testing.T) {
	if VerifyWebhookSignature([]byte(`{}`), "whsec_test", "") {
		t.Error("empty signature accepted")
	}
}

func TestVerifyWebhookSignatureUppercaseHex(t *testing.T) {
	body := `{"event":"customer.created"}`
	sig := sign(t, body, "whsec_test")
	upper := ""
	for _, r := range sig {
		if r >= 'a' && r <= 'f' {
			upper += string(r - 'a' + 'A')
		} else {
			upper += string(r)
		}
	}
	if !VerifyWebhookSignature([]byte(body), "whsec_test", upper) {
		t.Error("uppercase hex signature rejected")
	}
}

func TestComputeWebhookSignatureStable(t *testing.T) {
	got := ComputeWebhookSignature([]byte("payload"), "secret")
	want := sign(t, "payload", "secret")
	if got != want {
		t.Errorf("ComputeWebhookSignature = %q, want %q", got, want)
	}
}
