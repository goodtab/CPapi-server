//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TrigerConfigInfo struct {
	TrigerId string
	Secret   string
	CfgList  []*project_triger_api.TrigerConfig
}

type TrigerMsgHandler func(msgInfo *project_triger_api.TrigerMsgInfo) error

type QueryTrigerInfoHandler func(trigerTypeId, trigerId string) (*TrigerConfigInfo, bool)

type TrigerRunner interface {
	Init(group *gin.RouterGroup, queryHandler QueryTrigerInfoHandler, msgHandler TrigerMsgHandler, logger *zap.Logger)
	GetTypeInfo() *project_triger_api.TrigerTypeInfo
}
