package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func MakeRefreshToken() string {
	key := make([]byte, 32)
	src, err := rand.Read(key)
	if err != nil {
		return ""
	}

	strgTkn := fmt.Sprintf("%v", src)
	tkn := hex.EncodeToString([]byte(strgTkn))
	return tkn
}
