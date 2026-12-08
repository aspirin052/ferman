// Package signing implements FERMAN's own Ed25519 signatures for releases and
// distributed packages (decision record 0004).
//
// A signature is a small JSON envelope stored next to the artifact
// (for example ferman-agent.exe and ferman-agent.exe.sig). The envelope holds
// a signed payload that names the artifact and pins its SHA-256 digest and
// size, so the large artifact itself never has to be loaded into memory:
//
//	{
//	  "format": "ferman-sig-v1",
//	  "key_id": "3f9a0c1d2e4b5a69",
//	  "payload": "<base64 of the payload JSON>",
//	  "signature": "<base64 of the Ed25519 signature>"
//	}
//
// The Ed25519 signature covers SignatureContext followed by the exact payload
// bytes. The context string separates these signatures from anything else the
// same key might sign in the future (for example server commands).
//
// Callers must verify the exact bytes they are going to execute: copy the
// download into a directory only SYSTEM/root can write, verify that copy, and
// run it from there. Verifying one file and executing another path is a
// time-of-check/time-of-use bug.
package signing

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

const (
	// Format identifies the envelope layout. A new layout gets a new value;
	// verifiers reject formats they do not know.
	Format = "ferman-sig-v1"

	// SignatureContext is prepended to the payload before signing.
	SignatureContext = "FERMAN-ARTIFACT-SIGNATURE-V1\x00"

	// MaxEnvelopeSize bounds how much of a signature file is read.
	MaxEnvelopeSize = 64 << 10
)

// Errors returned by Verify. Callers may use errors.Is to tell them apart;
// every one of them means "do not run this artifact".
var (
	ErrMalformed        = errors.New("signing: malformed signature envelope")
	ErrUnknownKey       = errors.New("signing: signature made with an untrusted key")
	ErrBadSignature     = errors.New("signing: signature verification failed")
	ErrArtifactMismatch = errors.New("signing: artifact does not match signed digest")
)

// Payload is the signed statement about one artifact.
type Payload struct {
	Name     string    `json:"name"`      // file name, e.g. ferman-agent-windows-amd64.exe
	Version  string    `json:"version"`   // release or package version
	SHA256   string    `json:"sha256"`    // lowercase hex digest of the artifact
	Size     int64     `json:"size"`      // artifact size in bytes
	SignedAt time.Time `json:"signed_at"` // informational; not a validity window
}

type envelope struct {
	Format    string `json:"format"`
	KeyID     string `json:"key_id"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// KeyID returns the identifier of a public key: the first 8 bytes of its
// SHA-256 digest, hex encoded. It selects the key during verification and lets
// keys be rotated without ambiguity.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

// GenerateKey creates a new Ed25519 key pair from crypto/rand.
func GenerateKey() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

// Sign reads the artifact from r and returns a signature envelope for it.
func Sign(priv ed25519.PrivateKey, name, version string, r io.Reader, now time.Time) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New("signing: invalid private key")
	}
	if name == "" || version == "" {
		return nil, errors.New("signing: name and version are required")
	}
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		return nil, fmt.Errorf("signing: reading artifact: %w", err)
	}
	payload, err := json.Marshal(Payload{
		Name:     name,
		Version:  version,
		SHA256:   hex.EncodeToString(h.Sum(nil)),
		Size:     n,
		SignedAt: now.UTC().Truncate(time.Second),
	})
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, signedMessage(payload))
	pub := priv.Public().(ed25519.PublicKey)
	out, err := json.MarshalIndent(envelope{
		Format:    Format,
		KeyID:     KeyID(pub),
		Payload:   base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// Verify checks a signature envelope against the trusted keys and the
// artifact read from r. It returns the signed payload only if the signature is
// valid and the artifact's size and SHA-256 digest match it.
//
// Verify does not judge the payload's name or version: the caller must check
// that the payload names the artifact it asked for and that the version is
// not older than the one installed (rollback protection).
func Verify(keys *KeyRing, sigFile []byte, r io.Reader) (*Payload, error) {
	p, err := VerifyEnvelope(keys, sigFile)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	// Read at most one byte more than the signed size so a huge or endless
	// stream cannot keep us hashing forever.
	n, err := io.Copy(h, io.LimitReader(r, p.Size+1))
	if err != nil {
		return nil, fmt.Errorf("signing: reading artifact: %w", err)
	}
	if n != p.Size {
		return nil, fmt.Errorf("%w: size %d, signed size %d", ErrArtifactMismatch, n, p.Size)
	}
	want, err := hex.DecodeString(p.SHA256)
	if err != nil || len(want) != sha256.Size {
		return nil, fmt.Errorf("%w: bad digest in payload", ErrMalformed)
	}
	if subtle.ConstantTimeCompare(h.Sum(nil), want) != 1 {
		return nil, fmt.Errorf("%w: SHA-256 differs", ErrArtifactMismatch)
	}
	return p, nil
}

// VerifyEnvelope checks only the envelope's signature and returns its payload.
// The payload says nothing about a file until its digest has been compared;
// use Verify unless you hash the artifact yourself.
func VerifyEnvelope(keys *KeyRing, sigFile []byte) (*Payload, error) {
	if len(sigFile) > MaxEnvelopeSize {
		return nil, fmt.Errorf("%w: envelope too large", ErrMalformed)
	}
	var env envelope
	dec := json.NewDecoder(bytes.NewReader(sigFile))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&env); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if env.Format != Format {
		return nil, fmt.Errorf("%w: unsupported format %q", ErrMalformed, env.Format)
	}
	pub := keys.lookup(env.KeyID)
	if pub == nil {
		return nil, fmt.Errorf("%w: key id %q", ErrUnknownKey, env.KeyID)
	}
	payload, err := base64.StdEncoding.Strict().DecodeString(env.Payload)
	if err != nil {
		return nil, fmt.Errorf("%w: payload encoding", ErrMalformed)
	}
	sig, err := base64.StdEncoding.Strict().DecodeString(env.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, fmt.Errorf("%w: signature encoding", ErrMalformed)
	}
	if !ed25519.Verify(pub, signedMessage(payload), sig) {
		return nil, ErrBadSignature
	}

	// Only signed bytes are parsed from here on.
	var p Payload
	pdec := json.NewDecoder(bytes.NewReader(payload))
	pdec.DisallowUnknownFields()
	if err := pdec.Decode(&p); err != nil {
		return nil, fmt.Errorf("%w: payload: %v", ErrMalformed, err)
	}
	if p.Name == "" || p.Version == "" || p.Size < 0 || len(p.SHA256) != 2*sha256.Size {
		return nil, fmt.Errorf("%w: incomplete payload", ErrMalformed)
	}
	return &p, nil
}

func signedMessage(payload []byte) []byte {
	msg := make([]byte, 0, len(SignatureContext)+len(payload))
	msg = append(msg, SignatureContext...)
	return append(msg, payload...)
}
