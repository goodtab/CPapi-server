//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_dao

import "go.mongodb.org/mongo-driver/mongo"

var AgentSecretDao *_AgentSecretDao
var TrigerInfoDao *_TrigerInfoDao
var ActionInfoDao *_ActionInfoDao
var MsgIndexDao *_MsgIndexDao
var MsgContentDao *_MsgContentDao
var AgentInfoDao *_AgentInfoDao
var ActionTplInfoDao *_ActionTplInfoDao
var ExecResultDao *_ExecResultDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AgentSecretDao, err = newAgentSecretDao(mgoDb)
	if err != nil {
		return
	}
	TrigerInfoDao, err = newTrigerInfoDao(mgoDb)
	if err != nil {
		return
	}
	ActionInfoDao, err = newActionInfoDao(mgoDb)
	if err != nil {
		return
	}
	MsgIndexDao, err = newMsgIndexDao(mgoDb)
	if err != nil {
		return
	}
	MsgContentDao, err = newMsgContentDao(mgoDb)
	if err != nil {
		return
	}
	AgentInfoDao, err = newAgentInfoDao(mgoDb)
	if err != nil {
		return
	}
	ActionTplInfoDao, err = newActionTplInfoDao(mgoDb)
	if err != nil {
		return
	}
	ExecResultDao, err = newExecResultDao(mgoDb)
	if err != nil {
		return
	}
	return
}
