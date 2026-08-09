package main

import (
	"gorm.io/gorm"

	"golang.org/x/crypto/bcrypt"
)

var (
	bcryptCost = 12
	dummyHash  = func() string {
		h, _ := bcrypt.GenerateFromPassword([]byte("dand_dummy_salt_mitigation"), 12)
		return string(h)
	}()
)

func hashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(b), err
}

func checkPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// seedAdmin creates the admin account if it doesn't exist yet.
func seedAdmin(db *gorm.DB) error {
	exists, err := dbCheckAnyUserExists(db)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	hash, err := hashPassword("admin1234")
	if err != nil {
		return err
	}
	_, err = dbCreateUser(db, "admin@dand.kr", hash)
	return err
}
