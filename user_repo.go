package main

import (
	"errors"
	"gorm.io/gorm"
)

func dbCreateUser(db *gorm.DB, email, hash string) (*User, error) {
	u := &User{
		Email:        email,
		PasswordHash: hash,
	}
	if err := db.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func dbGetUserByEmail(db *gorm.DB, email string) (*User, error) {
	var u User
	if err := db.Where("email = ?", email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func dbGetUserByID(db *gorm.DB, id int64) (*User, error) {
	var u User
	if err := db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func dbUpdatePassword(db *gorm.DB, userID int64, hash string) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("password_hash", hash).Error
}

func dbCheckAnyUserExists(db *gorm.DB) (bool, error) {
	var count int64
	err := db.Model(&User{}).Count(&count).Error
	return count > 0, err
}

