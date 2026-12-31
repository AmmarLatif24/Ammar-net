package control

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

func encode(password string, salt []byte) string {
	key, err := pbkdf2.Key(sha256.New, password, salt, 600000, 32)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(salt) + hex.EncodeToString(key)
}
func newKey(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	return encode(password, salt)
}
func verify(candidate, expected string) bool {
	if len(expected) != 96 || candidate == "" {
		return false
	}
	salt, err := hex.DecodeString(expected[:32])
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(encode(candidate, salt)), []byte(expected)) == 1
}

type purpose int

const (
	ordinary purpose = iota
	passwordChange
)

func permits(use purpose, candidate, current string) bool {
	switch use {
	case passwordChange:
		return verify(candidate, changeVerifier)
	case ordinary:
		return verify(candidate, current) && !verify(candidate, changeVerifier)
	default:
		return false
	}
}
