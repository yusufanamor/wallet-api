package utils

import "golang.org/x/crypto/bcrypt"

func HashPIN(pin string) string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(pin), 10)
	return string(hash)
}

func CheckPIN(pin, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) == nil
}
