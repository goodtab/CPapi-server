//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitcode_triger

import (
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const _RUNNER_NAME = "gitcode"

type GitCodeTrigerRunner struct {
	queryHandler core.QueryTrigerInfoHandler
	msgHandler   core.TrigerMsgHandler
	logger       *zap.Logger
}

func NewGitCodeTrigerRunner() core.TrigerRunner {
	return &GitCodeTrigerRunner{}
}

func (tr *GitCodeTrigerRunner) Init(group *gin.RouterGroup, queryHandler core.QueryTrigerInfoHandler, msgHandler core.TrigerMsgHandler, logger *zap.Logger) {
	tr.queryHandler = queryHandler
	tr.msgHandler = msgHandler
	tr.logger = logger

	runnerUrl := fmt.Sprintf("/%s/:id", _RUNNER_NAME)
	group.POST(runnerUrl, func(c *gin.Context) {
		id := c.Param("id")
		cfg, ok := tr.queryHandler(_RUNNER_NAME, id)
		if !ok {
			c.Status(404)
			return
		}
		tr.dispatch(c, cfg)
	})
}

func (tr *GitCodeTrigerRunner) GetTypeInfo() *project_triger_api.TrigerTypeInfo {
	//TODO
	return nil
}

func (tr *GitCodeTrigerRunner) dispatch(c *gin.Context, trigerCfg *core.TrigerConfigInfo) {
	evType := c.GetHeader("X-GitCode-Event")
	evId := c.GetHeader("X-GitCode-Delivery")
	if evType == "Push Hook" {
		//TODO
	} else if evType == "Issue Hook" {
		//TODO
	} else if evType == "Note Hook" {
		//TODO
	} else if evType == "Tag Push Hook" {
		//TODO
	}
	//TODO
	fmt.Println(evId)
}
