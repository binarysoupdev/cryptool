package crypt

import (
	"crypto/rand"
)

const NONCE_SIZE = 12 // AES-GCM

// Encrypt the plaintext and return the resulting ciphertext.
func (c Crypt) Encrypt(plaintext []byte) []byte {
	return c.EncryptAppend([]byte{}, plaintext)
}

// Encrypt the plaintext and appends the resulting ciphertext to dest. Returns the updated slice.
func (c Crypt) EncryptAppend(dest []byte, plaintext []byte) []byte {
	nonce := make([]byte, NONCE_SIZE)
	rand.Read(nonce)

	return c.cipher.Seal(append(dest, nonce...), nonce, plaintext, nil)
}
