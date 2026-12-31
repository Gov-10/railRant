package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	Memory     uint32
	Iterations uint32
	Paral      uint8
	SaltLen    uint32
	KeyLen     uint32
}

var def = &Params{Memory: 8 * 1024, Iterations: 2, Paral: 1, SaltLen: 16, KeyLen: 32}

func hashKey(uniqueKey string, p *Params) (string, error) {
	salt := make([]byte, p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(uniqueKey), salt, p.Iterations, p.Memory, p.Paral, p.KeyLen)
	b64salt := base64.RawStdEncoding.EncodeToString(salt)
	b64hash := base64.RawStdEncoding.EncodeToString(hash)
	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.Memory, p.Iterations, p.Paral, b64salt, b64hash)
	return encoded, nil
}
