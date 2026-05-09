package main

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(b), err
}

func checkPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// seedAdmin creates the admin account if it doesn't exist yet.
func seedAdmin(db *sql.DB) error {
	_, err := dbGetUserByEmail(db, "admin@dand.kr")
	if err == nil {
		return nil // already exists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	hash, err := hashPassword("admin1234")
	if err != nil {
		return err
	}
	_, err = dbCreateUser(db, "관리자", "admin@dand.kr", hash, "admin")
	return err
}
