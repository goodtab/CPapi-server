package utils

import (
	"crypto/sha256"
	"fmt"
)

func GenRobotSign(randomStr, token string, timeStamp int64) string {
	//hex(sha256(randomStr+token+timeStamp))
	content := fmt.Sprintf("%s%s%d", randomStr, token, timeStamp)
	sum := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%X", sum)
}

func GenCrawlerSign(randomStr, token string, timeStamp int64) string {
	return GenRobotSign(randomStr, token, timeStamp)
}
