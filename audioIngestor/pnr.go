package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func PnrHasher(pnr string, secret []byte) string {
	cleanPnr := strings.TrimSpace(strings.ReplaceAll(pnr, "-", ""))
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(cleanPnr))
	return hex.EncodeToString(mac.Sum(nil))
}
