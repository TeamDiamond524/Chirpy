package auth

import "github.com/alexedwards/argon2id"

func HashPassword(password string) (string, error) {
	hashed, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "",  err
	}

	return hashed, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	checked, _, err := argon2id.CheckHash(password, hash)
	if err != nil {
		return false, err
	}

	return checked, nil
}
