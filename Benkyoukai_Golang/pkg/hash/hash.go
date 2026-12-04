// Package hash contains password hashing helpers.
package hash

import "golang.org/x/crypto/bcrypt"

// BcryptHash hashes a password using a random salt. Handle the error before saving.
func BcryptHash(password string) (string, error) {
	value, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(value), nil
}

// BcryptCheck checks a plaintext password against a stored bcrypt hash.
func BcryptCheck(password, hashed string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)) == nil
}
