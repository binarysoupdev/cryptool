package crypt

import (
	"fmt"
)

// Decrypt the ciphertext and return the resulting plaintext. Also returns any decryption errors.
func (c Crypt) Decrypt(ciphertext []byte) ([]byte, error) {
	return c.DecryptAppend([]byte{}, ciphertext)
}

// Decrypt the ciphertext and appends to dest. Returns the updated slice any decryption errors.
func (c Crypt) DecryptAppend(dest []byte, ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < NONCE_SIZE+1 {
		return nil, fmt.Errorf("invalid ciphertext length: %d", len(ciphertext))
	}

	return c.cipher.Open(dest, ciphertext[:NONCE_SIZE], ciphertext[NONCE_SIZE:], nil)
}
