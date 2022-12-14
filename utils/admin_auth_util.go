package utils

import (
	"crypto/des"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

func DiffAdminAuthTime(timeStamp int64) int64 {
	return time.Now().Unix() - (timeStamp / 1000)
}

func GenAdminAuthSignCode(timeStamp int64, randomStr, secretStr string) (string, error) {
	k := []byte{}
	k = append(k, ([]byte(secretStr))[:16]...)
	k = append(k, ([]byte(secretStr))[:8]...)
	c, err := des.NewTripleDESCipher(k)
	if err != nil {
		return "", err
	}
	v := fmt.Sprintf("%s:%d:%s", randomStr, timeStamp, secretStr)
	for {
		if len(v)%c.BlockSize() == 0 {
			break
		} else {
			v = v + " "
		}
	}
	dst := make([]byte, len(v))
	c.Encrypt(dst, []byte(v))
	h := sha256.New()
	authCode := h.Sum(dst)
	authCodeStr := hex.EncodeToString(authCode)
	return strings.ToLower(authCodeStr), nil
}
