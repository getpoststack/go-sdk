package poststack

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func sign(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySingleSignatureBackwardCompatible(t *testing.T) {
	payload := `{"event":"email.delivered","id":123}`
	header := "sha256=" + sign(payload, "secret_a")
	if !verifyWebhookSignature([]byte(payload), header, "secret_a") {
		t.Fatal("valid single signature should verify")
	}
	if verifyWebhookSignature([]byte(payload), header, "secret_b") {
		t.Fatal("wrong secret must not verify")
	}
	if verifyWebhookSignature([]byte(payload+" "), header, "secret_a") {
		t.Fatal("tampered payload must not verify")
	}
}

func TestVerifyGraceWindowAnyMatch(t *testing.T) {
	payload := `{"event":"email.delivered","id":123}`
	header := "sha256=" + sign(payload, "secret_new") + ",sha256=" + sign(payload, "secret_old")

	if !verifyWebhookSignature([]byte(payload), header, "secret_new") {
		t.Fatal("consumer on the new secret should verify")
	}
	if !verifyWebhookSignature([]byte(payload), header, "secret_old") {
		t.Fatal("consumer still on the old secret should verify")
	}
	if verifyWebhookSignature([]byte(payload), header, "secret_other") {
		t.Fatal("unrelated secret must not verify")
	}
}

func TestVerifyToleratesWhitespaceAndIgnoresOtherSchemes(t *testing.T) {
	payload := `{"event":"email.delivered","id":123}`
	header := "sha512=deadbeef, sha256=" + sign(payload, "a")
	if !verifyWebhookSignature([]byte(payload), header, "a") {
		t.Fatal("non-sha256 schemes should be ignored and the sha256 element used")
	}
}

func TestVerifyRejectsMalformed(t *testing.T) {
	payload := `{"event":"email.delivered","id":123}`
	for _, header := range []string{
		"",
		"deadbeef",
		"sha256=",
		"sha256=abc",
		"sha256=zzzz",
		"sha512=deadbeefdeadbeef",
	} {
		if verifyWebhookSignature([]byte(payload), header, "a") {
			t.Fatalf("malformed header %q must not verify", header)
		}
	}
}
