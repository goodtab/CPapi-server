//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_dao

import "go.mongodb.org/mongo-driver/mongo"

var AgentSecretDao *_AgentSecretDao
var TrigerInfoDao *_TrigerInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AgentSecretDao, err = newAgentSecretDao(mgoDb)
	if err != nil {
		return
	}
	TrigerInfoDao, err = newTrigerInfoDao(mgoDb)
	if err != nil {
		return
	}
	//TODO
	return
}
