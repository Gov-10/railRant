package main

import (
	"crypto/rand"
	"encoding/base32"
)

func generateKey() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	key := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	return key[:4] + "-" + key[4:8] + "-" + key[8:12] + "-" + key[12:], nil
}
