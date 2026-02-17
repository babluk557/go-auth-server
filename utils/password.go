package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword hashes plain password
func HashPassword(password string) (string, error) {

	bytes, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	return string(bytes), err
}

// ComparePassword compares hashed and plain password
func ComparePassword(hashed string, plain string) bool {

	err := bcrypt.CompareHashAndPassword(
		[]byte(hashed),
		[]byte(plain),
	)

	return err == nil
}
