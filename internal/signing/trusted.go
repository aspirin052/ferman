package signing

import "fmt"

// trustedKeysPEM lists the public keys compiled into every FERMAN binary.
// The agent trusts these and nothing else.
//
// The production key has not been generated yet (see
// docs/guncelleme-anahtari.md). Until it is added here the list is empty and
// TrustedKeyRing rejects every signature: the agent fails closed.
//
// To rotate: add the new key, ship a release signed with the old key, start
// signing with the new key, then remove the old key in a later release.
var trustedKeysPEM = []string{}

// TrustedKeyRing returns the key ring built from the compiled-in public keys.
func TrustedKeyRing() (*KeyRing, error) {
	kr, err := NewKeyRing()
	if err != nil {
		return nil, err
	}
	for i, p := range trustedKeysPEM {
		pub, err := ParsePublicKeyPEM([]byte(p))
		if err != nil {
			return nil, fmt.Errorf("signing: trusted key %d: %w", i, err)
		}
		kr.keys[KeyID(pub)] = pub
	}
	return kr, nil
}
