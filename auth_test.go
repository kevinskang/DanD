package main

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := hashPassword("secret123")
	if err != nil {
		t.Fatalf("hashPassword error: %v", err)
	}
	if hash == "" || hash == "secret123" {
		t.Fatal("hash should be non-empty and different from plaintext")
	}
	if !checkPassword(hash, "secret123") {
		t.Error("checkPassword should return true for correct password")
	}
	if checkPassword(hash, "wrong") {
		t.Error("checkPassword should return false for wrong password")
	}
}

func TestHashIsUnique(t *testing.T) {
	h1, _ := hashPassword("same")
	h2, _ := hashPassword("same")
	if h1 == h2 {
		t.Error("bcrypt hashes should be unique due to random salt")
	}
}
