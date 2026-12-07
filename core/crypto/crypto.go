// Package crypto derives network secrets and seals signaling payloads.
package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strings"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

// OverlayPrefix is the address range of the overlay network.
var OverlayPrefix = netip.MustParsePrefix("100.96.0.0/16")

// NetworkSecrets holds the values derived from a shared network key.
type NetworkSecrets struct {
	ID     string // public topic tag on Nostr relays
	encKey [32]byte
}

// Derive turns a human network key into a topic ID and an encryption key.
func Derive(networkKey string) (*NetworkSecrets, error) {
	k := strings.TrimSpace(networkKey)
	if len(k) < 8 {
		return nil, errors.New("network key must have at least 8 characters")
	}
	salt := []byte("gundil-network-v1")
	s := &NetworkSecrets{}
	id := make([]byte, 16)
	if _, err := io.ReadFull(hkdf.New(sha256.New, []byte(k), salt, []byte("id")), id); err != nil {
		return nil, err
	}
	s.ID = hex.EncodeToString(id)
	if _, err := io.ReadFull(hkdf.New(sha256.New, []byte(k), salt, []byte("enc")), s.encKey[:]); err != nil {
		return nil, err
	}
	return s, nil
}

// Fingerprint returns a short code of the network key, for people to compare keys.
// Two peers join the same network only if their fingerprints match. It is "" for an invalid key.
func Fingerprint(networkKey string) string {
	s, err := Derive(networkKey)
	if err != nil {
		return ""
	}
	id := strings.ToUpper(s.ID[:8])
	return id[:4] + "-" + id[4:]
}

// Seal encrypts plaintext and returns base64 text.
func (s *NetworkSecrets) Seal(plain []byte) (string, error) {
	aead, err := chacha20poly1305.NewX(s.encKey[:])
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize(), aead.NonceSize()+len(plain)+aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(aead.Seal(nonce, nonce, plain, nil)), nil
}

// Open decrypts text made by Seal.
func (s *NetworkSecrets) Open(text string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(s.encKey[:])
	if err != nil {
		return nil, err
	}
	if len(raw) < aead.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	return aead.Open(nil, raw[:aead.NonceSize()], raw[aead.NonceSize():], nil)
}

// OverlayIP derives a stable overlay address from a public key (hex).
// attempt changes the result when an address collision occurs.
// The last octet is never 0 or 255.
func OverlayIP(pubkey string, attempt int) netip.Addr {
	h := sha256.Sum256([]byte(fmt.Sprintf("gundil-ip:%s:%d", pubkey, attempt)))
	third := h[0]
	fourth := 1 + h[1]%254
	if third == 0 && fourth == 1 {
		fourth = 2 // 100.96.0.1 is reserved
	}
	return netip.AddrFrom4([4]byte{100, 96, third, fourth})
}

// RandomKey returns a new random network key that users can share.
func RandomKey() string {
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
