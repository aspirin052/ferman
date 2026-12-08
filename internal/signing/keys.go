package signing

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
)

// KeyRing is a set of trusted public keys, indexed by KeyID. More than one key
// is allowed so that a new key can be shipped before the old one is retired.
type KeyRing struct {
	keys map[string]ed25519.PublicKey
}

// NewKeyRing returns a key ring holding the given public keys.
func NewKeyRing(pubs ...ed25519.PublicKey) (*KeyRing, error) {
	kr := &KeyRing{keys: make(map[string]ed25519.PublicKey, len(pubs))}
	for _, pub := range pubs {
		if len(pub) != ed25519.PublicKeySize {
			return nil, errors.New("signing: invalid public key")
		}
		kr.keys[KeyID(pub)] = append(ed25519.PublicKey(nil), pub...)
	}
	return kr, nil
}

// Len reports how many keys the ring holds.
func (kr *KeyRing) Len() int {
	if kr == nil {
		return 0
	}
	return len(kr.keys)
}

// IDs returns the key IDs in the ring, in no particular order.
func (kr *KeyRing) IDs() []string {
	if kr == nil {
		return nil
	}
	ids := make([]string, 0, len(kr.keys))
	for id := range kr.keys {
		ids = append(ids, id)
	}
	return ids
}

func (kr *KeyRing) lookup(id string) ed25519.PublicKey {
	if kr == nil {
		return nil
	}
	return kr.keys[id]
}

// Keys are stored in the standard PEM encodings, so OpenSSL can read them too:
// PKCS#8 "PRIVATE KEY" for the private key and PKIX "PUBLIC KEY" for the
// public key.

// MarshalPrivateKeyPEM encodes a private key as PKCS#8 PEM.
func MarshalPrivateKeyPEM(priv ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// ParsePrivateKeyPEM decodes a PKCS#8 PEM Ed25519 private key.
func ParsePrivateKeyPEM(data []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, errors.New("signing: no PEM \"PRIVATE KEY\" block found")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("signing: parsing private key: %w", err)
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("signing: private key is %T, want Ed25519", key)
	}
	return priv, nil
}

// MarshalPublicKeyPEM encodes a public key as PKIX PEM.
func MarshalPublicKeyPEM(pub ed25519.PublicKey) ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}

// ParsePublicKeyPEM decodes a PKIX PEM Ed25519 public key.
func ParsePublicKeyPEM(data []byte) (ed25519.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, errors.New("signing: no PEM \"PUBLIC KEY\" block found")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("signing: parsing public key: %w", err)
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("signing: public key is %T, want Ed25519", key)
	}
	return pub, nil
}
