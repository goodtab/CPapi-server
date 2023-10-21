package utils

import (
	"crypto/sha256"
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
)

func genSign(randomStr, token string, timeStamp int64) string {
	//hex(sha256(randomStr+token+timeStamp))
	content := fmt.Sprintf("%s%s%d", randomStr, token, timeStamp)
	sum := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%X", sum)
}

func GenCrawlerSign(randomStr, token string, timeStamp int64) string {
	return genSign(randomStr, token, timeStamp)
}

func GenCiCdRunnerSign(reqAction project_cicd_api.REQ_ACTION, randomStr, token string, timeStamp int64) string {
	actionStr := ""
	if reqAction == project_cicd_api.REQ_ACTION_REQ_ACTION_READ {
		actionStr = "READ:"
	} else if reqAction == project_cicd_api.REQ_ACTION_REQ_ACTION_EXEC {
		actionStr = "EXEC:"
	} else if reqAction == project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER {
		actionStr = "RUNNER:"
	}
	return genSign(randomStr, actionStr+token, timeStamp)
}
