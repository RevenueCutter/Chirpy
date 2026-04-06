package auth

import(
	"encoding/hex"
	"crypto/rand"
)

func MakeRefreshToken() string {
	token := make([]byte, 32)
	rand.Read(token)

	return hex.EncodeToString(token)
}
