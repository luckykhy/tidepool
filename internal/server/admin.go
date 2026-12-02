package server

import "golang.org/x/crypto/bcrypt"

func EnsureAdmin(store *Store, username, cred string) error {
	user, err := store.GetUserByUsername(username)
	if err != nil {
		return err
	}
	if user != nil {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cred), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return store.CreateUser(username, string(hash), "admin", 9999)
}
