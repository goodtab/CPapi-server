//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_impl

import (
	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
	"atomgit.com/openlinksaas-org/api-server/triger_impl/gitcode_triger"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var TrigerRunnerList []core.TrigerRunner = []core.TrigerRunner{}

func Init(group *gin.RouterGroup, logger *zap.Logger) {
	runerList := []core.TrigerRunner{
		gitcode_triger.NewGitCodeTrigerRunner(),
		//TODO
	}
	for _, runner := range runerList {
		runner.Init(group, queryHandler, msgHandler, logger)
	}

	TrigerRunnerList = runerList
}

func queryHandler(trigerTypeId, trigerId string) (*core.TrigerConfigInfo, bool) {
	//TODO
	return nil, false
}

func msgHandler(msgInfo *project_triger_api.TrigerMsgInfo) error {
	//TODO
	return nil
}
