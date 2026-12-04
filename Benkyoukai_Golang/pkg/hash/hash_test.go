package hash

import (
	"strings"
	"testing"
)

func TestBcryptHashAndCheck(t *testing.T) {
	password := "test-password"
	first, err := BcryptHash(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BcryptHash(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !BcryptCheck(password, first) || BcryptCheck("wrong", first) {
		t.Fatal("bcrypt hashing or comparison failed")
	}
	if _, err := BcryptHash(strings.Repeat("x", 73)); err == nil {
		t.Fatal("expected bcrypt to reject a password longer than 72 bytes")
	}
}
