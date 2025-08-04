package utils

import (
	"golang.org/x/crypto/bcrypt"
)

func Hash(toHash string, cost ...int) (string, error) {
	actualCost := bcrypt.DefaultCost
	if len(cost) > 0 {
		actualCost = cost[0]
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(toHash), actualCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func VerifyHash(hash, toVerify string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(toVerify))
}
