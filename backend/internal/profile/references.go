package profile

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
)

type References struct {
	aead cipher.AEAD
}

func NewReferences(secret string) (*References, error) {
	key := sha256.Sum256([]byte("ITAM public profile references v1\x00" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &References{aead: aead}, nil
}

func (r *References) Seal(user int64) string {
	var data [8]byte
	binary.BigEndian.PutUint64(data[:], uint64(user))
	return base64.RawURLEncoding.EncodeToString(r.aead.Seal(nil, nil, data[:], nil))
}

func (r *References) Open(ref string) (int64, bool) {
	if len(ref) != base64.RawURLEncoding.EncodedLen(8+r.aead.Overhead()) {
		return 0, false
	}
	data, err := base64.RawURLEncoding.DecodeString(ref)
	if err != nil {
		return 0, false
	}
	data, err = r.aead.Open(nil, nil, data, nil)
	if err != nil || len(data) != 8 {
		return 0, false
	}
	user := int64(binary.BigEndian.Uint64(data))
	return user, user > 0
}
