package signing

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func newTestKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey, *KeyRing) {
	t.Helper()
	pub, priv, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	kr, err := NewKeyRing(pub)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv, kr
}

func mustSign(t *testing.T, priv ed25519.PrivateKey, artifact []byte) []byte {
	t.Helper()
	sig, err := Sign(priv, "ferman-agent.exe", "v0.0.1", bytes.NewReader(artifact), testNow)
	if err != nil {
		t.Fatal(err)
	}
	return sig
}

func decodeEnvelope(t *testing.T, sig []byte) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal(sig, &env); err != nil {
		t.Fatal(err)
	}
	return env
}

func encodeEnvelope(t *testing.T, env envelope) []byte {
	t.Helper()
	b, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSignVerifyRoundTrip(t *testing.T) {
	_, priv, kr := newTestKey(t)
	artifact := []byte("pretend this is an agent binary")
	sig := mustSign(t, priv, artifact)

	p, err := Verify(kr, sig, bytes.NewReader(artifact))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if p.Name != "ferman-agent.exe" || p.Version != "v0.0.1" || p.Size != int64(len(artifact)) {
		t.Fatalf("unexpected payload: %+v", p)
	}
	if !p.SignedAt.Equal(testNow) {
		t.Fatalf("SignedAt = %v, want %v", p.SignedAt, testNow)
	}
}

func TestVerifyEmptyArtifact(t *testing.T) {
	_, priv, kr := newTestKey(t)
	sig := mustSign(t, priv, nil)
	if _, err := Verify(kr, sig, bytes.NewReader(nil)); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

func TestVerifyRejectsModifiedArtifact(t *testing.T) {
	_, priv, kr := newTestKey(t)
	artifact := []byte("original content")
	sig := mustSign(t, priv, artifact)

	cases := map[string][]byte{
		"flipped byte": []byte("original contenT"),
		"truncated":    artifact[:len(artifact)-1],
		"appended":     append(append([]byte(nil), artifact...), 'x'),
		"empty":        nil,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Verify(kr, sig, bytes.NewReader(data))
			if !errors.Is(err, ErrArtifactMismatch) {
				t.Fatalf("err = %v, want ErrArtifactMismatch", err)
			}
		})
	}
}

func TestVerifyRejectsUntrustedKey(t *testing.T) {
	_, priv, _ := newTestKey(t)
	_, _, otherRing := newTestKey(t)
	artifact := []byte("data")
	sig := mustSign(t, priv, artifact)

	if _, err := Verify(otherRing, sig, bytes.NewReader(artifact)); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("err = %v, want ErrUnknownKey", err)
	}
}

func TestVerifyRejectsKeyIDSwap(t *testing.T) {
	// Signed by an attacker key, but claims the trusted key's ID.
	trustedPub, _, kr := newTestKey(t)
	_, attackerPriv, _ := newTestKey(t)
	artifact := []byte("data")
	env := decodeEnvelope(t, mustSign(t, attackerPriv, artifact))
	env.KeyID = KeyID(trustedPub)

	_, err := Verify(kr, encodeEnvelope(t, env), bytes.NewReader(artifact))
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

func TestVerifyRejectsTamperedPayload(t *testing.T) {
	_, priv, kr := newTestKey(t)
	artifact := []byte("data")
	env := decodeEnvelope(t, mustSign(t, priv, artifact))

	payload, _ := base64.StdEncoding.DecodeString(env.Payload)
	payload = bytes.Replace(payload, []byte("v0.0.1"), []byte("v9.9.9"), 1)
	env.Payload = base64.StdEncoding.EncodeToString(payload)

	_, err := Verify(kr, encodeEnvelope(t, env), bytes.NewReader(artifact))
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	_, priv, kr := newTestKey(t)
	artifact := []byte("data")
	env := decodeEnvelope(t, mustSign(t, priv, artifact))

	sig, _ := base64.StdEncoding.DecodeString(env.Signature)
	sig[0] ^= 0x01
	env.Signature = base64.StdEncoding.EncodeToString(sig)

	_, err := Verify(kr, encodeEnvelope(t, env), bytes.NewReader(artifact))
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

func TestVerifyRequiresSignatureContext(t *testing.T) {
	// A signature over the bare payload (no context prefix) must not verify,
	// so signatures made by the same key for another purpose cannot be reused.
	_, priv, kr := newTestKey(t)
	artifact := []byte("data")
	env := decodeEnvelope(t, mustSign(t, priv, artifact))

	payload, _ := base64.StdEncoding.DecodeString(env.Payload)
	env.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, payload))

	_, err := Verify(kr, encodeEnvelope(t, env), bytes.NewReader(artifact))
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

func TestVerifyRejectsMalformedEnvelopes(t *testing.T) {
	_, priv, kr := newTestKey(t)
	artifact := []byte("data")
	good := decodeEnvelope(t, mustSign(t, priv, artifact))

	wrongFormat := good
	wrongFormat.Format = "ferman-sig-v0"
	badB64 := good
	badB64.Signature = "!!!"
	shortSig := good
	shortSig.Signature = base64.StdEncoding.EncodeToString([]byte("short"))

	cases := map[string][]byte{
		"not json":       []byte("hello"),
		"empty":          nil,
		"wrong format":   encodeEnvelope(t, wrongFormat),
		"bad base64":     encodeEnvelope(t, badB64),
		"short sig":      encodeEnvelope(t, shortSig),
		"unknown field":  bytes.Replace(encodeEnvelope(t, good), []byte(`{`), []byte(`{"extra":1,`), 1),
		"oversized file": []byte(strings.Repeat(" ", MaxEnvelopeSize+1)),
	}
	for name, sig := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Verify(kr, sig, bytes.NewReader(artifact))
			if !errors.Is(err, ErrMalformed) {
				t.Fatalf("err = %v, want ErrMalformed", err)
			}
		})
	}
}

func TestVerifyRejectsIncompleteSignedPayload(t *testing.T) {
	// Even a correctly signed payload is refused if it lacks required fields.
	pub, priv, kr := newTestKey(t)
	payload := []byte(`{"name":"","version":"v1","sha256":"00","size":0,"signed_at":"2026-12-08T12:00:00Z"}`)
	sig := encodeEnvelope(t, envelope{
		Format:    Format,
		KeyID:     KeyID(pub),
		Payload:   base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, signedMessage(payload))),
	})
	if _, err := Verify(kr, sig, bytes.NewReader(nil)); !errors.Is(err, ErrMalformed) {
		t.Fatalf("err = %v, want ErrMalformed", err)
	}
}

func TestVerifyWithNilOrEmptyRingFailsClosed(t *testing.T) {
	_, priv, _ := newTestKey(t)
	artifact := []byte("data")
	sig := mustSign(t, priv, artifact)
	empty, _ := NewKeyRing()

	for name, kr := range map[string]*KeyRing{"nil": nil, "empty": empty} {
		t.Run(name, func(t *testing.T) {
			if _, err := Verify(kr, sig, bytes.NewReader(artifact)); !errors.Is(err, ErrUnknownKey) {
				t.Fatalf("err = %v, want ErrUnknownKey", err)
			}
		})
	}
}

func TestKeyRingRotation(t *testing.T) {
	oldPub, oldPriv, _ := newTestKey(t)
	newPub, newPriv, _ := newTestKey(t)
	kr, err := NewKeyRing(oldPub, newPub)
	if err != nil {
		t.Fatal(err)
	}
	artifact := []byte("data")
	for _, priv := range []ed25519.PrivateKey{oldPriv, newPriv} {
		if _, err := Verify(kr, mustSign(t, priv, artifact), bytes.NewReader(artifact)); err != nil {
			t.Fatalf("Verify: %v", err)
		}
	}
}

func TestSignRejectsBadInput(t *testing.T) {
	_, priv, _ := newTestKey(t)
	if _, err := Sign(priv, "", "v1", bytes.NewReader(nil), testNow); err == nil {
		t.Error("empty name accepted")
	}
	if _, err := Sign(priv, "a", "", bytes.NewReader(nil), testNow); err == nil {
		t.Error("empty version accepted")
	}
	if _, err := Sign(priv[:10], "a", "v1", bytes.NewReader(nil), testNow); err == nil {
		t.Error("short private key accepted")
	}
}

func TestPEMRoundTrip(t *testing.T) {
	pub, priv, _ := newTestKey(t)

	privPEM, err := MarshalPrivateKeyPEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	gotPriv, err := ParsePrivateKeyPEM(privPEM)
	if err != nil {
		t.Fatal(err)
	}
	if !gotPriv.Equal(priv) {
		t.Fatal("private key changed in PEM round trip")
	}

	pubPEM, err := MarshalPublicKeyPEM(pub)
	if err != nil {
		t.Fatal(err)
	}
	gotPub, err := ParsePublicKeyPEM(pubPEM)
	if err != nil {
		t.Fatal(err)
	}
	if !gotPub.Equal(pub) {
		t.Fatal("public key changed in PEM round trip")
	}

	if _, err := ParsePublicKeyPEM(privPEM); err == nil {
		t.Error("private key PEM accepted as public key")
	}
	if _, err := ParsePrivateKeyPEM(pubPEM); err == nil {
		t.Error("public key PEM accepted as private key")
	}
}

func TestKeyIDStable(t *testing.T) {
	pub, _, _ := newTestKey(t)
	if id := KeyID(pub); len(id) != 16 || id != KeyID(append(ed25519.PublicKey(nil), pub...)) {
		t.Fatalf("unexpected key id %q", id)
	}
}

func TestTrustedKeysParse(t *testing.T) {
	kr, err := TrustedKeyRing()
	if err != nil {
		t.Fatalf("compiled-in trusted keys are invalid: %v", err)
	}
	if kr.Len() != len(trustedKeysPEM) {
		t.Fatalf("ring has %d keys, want %d (duplicate key?)", kr.Len(), len(trustedKeysPEM))
	}
}
