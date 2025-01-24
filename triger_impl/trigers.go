//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_impl

import (
	"context"
	"math"
	"math/rand"
	"strings"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
	"atomgit.com/openlinksaas-org/api-server/triger_impl/gitcode_triger"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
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

func queryHandler(ctx context.Context, trigerTypeId, trigerId string) (*core.TrigerConfigInfo, bool) {
	trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, "", trigerId)
	if err != nil {
		return nil, false
	}
	cfgList := []*project_triger_api.TrigerConfig{}
	for _, cfgItem := range trigerItem.ConfigList {
		cfgList = append(cfgList, &project_triger_api.TrigerConfig{
			Key:   cfgItem.Key,
			Value: cfgItem.Value,
		})
	}

	return &core.TrigerConfigInfo{
		TrigerId:  trigerItem.TrigerId,
		ProjectId: trigerItem.ProjectId,
		Secret:    trigerItem.Secret,
		CfgList:   cfgList,
	}, false
}

func msgHandler(ctx context.Context, projectId string, msgInfo *project_triger_api.TrigerMsgInfo) error {
	//保存数据
	err := saveMsg(ctx, msgInfo)
	if err != nil {
		return err
	}
	//列出所有Agent
	agentItemList, err := triger_dao.AgentInfoDao.List(ctx, projectId)
	if err != nil {
		return err
	}
	//列出Action
	actionItemList, err := triger_dao.ActionInfoDao.List(ctx, msgInfo.TrigerId, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, actionItem := range actionItemList {
		sendMsgToAgentList(ctx, projectId, msgInfo, actionItem, agentItemList)
	}
	return nil
}

func sendMsgToAgentList(ctx context.Context, projectId string, msgInfo *project_triger_api.TrigerMsgInfo, actionItem *triger_dao.ActionInfoDbItem,
	agentItemList []*triger_dao.ExecAgentInfoDbItem) {
	filter := &project_triger_action_api.ActionFilter{}
	err := proto.Unmarshal(actionItem.FilterData, filter)
	if err != nil {
		//TODO log
		return
	}
	//检查属性是否匹配
	attrMap := map[string]string{}
	for _, attr := range msgInfo.AttrList {
		pos := strings.Index(attr, "=")
		if pos == -1 {
			continue
		}
		attrMap[attr[:pos]] = attr[pos+1:]
	}
	for _, filterItem := range filter.FilterItemList {
		match := false
		attrValue, ok := attrMap[filterItem.AttrKey]
		if !ok {
			return
		}
		for _, cmpValue := range filterItem.AttrValueList {
			if attrValue == cmpValue {
				match = true
				break
			}
		}
		if !match {
			return
		}
	}
	//增加额外属性
	msgInfo.AttrList = append(msgInfo.AttrList, actionItem.ExtraAttrList...)
	//过滤Agent
	newAgentItemList := []*triger_dao.ExecAgentInfoDbItem{}
	if actionItem.ExecOption.FiterByLabel {
		labelMap := map[string]bool{}
		for _, label := range actionItem.ExecOption.LableList {
			labelMap[label] = true
		}
		for _, agentItem := range agentItemList {
			match := false
			for _, label := range agentItem.LabelList {
				if labelMap[label] {
					match = true
					break
				}
			}
			if match {
				newAgentItemList = append(newAgentItemList, agentItem)
			}
		}
	} else {
		newAgentItemList = agentItemList
	}
	if len(newAgentItemList) == 0 {
		return
	}
	if actionItem.ExecOption.AllExec {
		for _, agentItem := range newAgentItemList {
			sendMsgToAgent(ctx, projectId, agentItem, msgInfo)
		}
	} else {
		n := rand.Intn(len(newAgentItemList))
		sendMsgToAgent(ctx, projectId, newAgentItemList[n], msgInfo)
	}
}

func sendMsgToAgent(ctx context.Context, projectId string, agentItem *triger_dao.ExecAgentInfoDbItem, msgInfo *project_triger_api.TrigerMsgInfo) {
	//TODO
}

func saveMsg(ctx context.Context, msgInfo *project_triger_api.TrigerMsgInfo) error {
	dbSess, err := dao.StartSession()
	if err != nil {
		return err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.MsgIndexDao.Insert(sessCtx, &triger_dao.MsgIndexDbItem{
			MsgId:     msgInfo.MsgId,
			TrigerId:  msgInfo.TrigerId,
			TimeStamp: msgInfo.TimeStamp,
			AttrList:  msgInfo.AttrList,
		})
		if err != nil {
			return nil, err
		}
		recordId := triger_dao.GenMsgRecordId(msgInfo.TrigerId, msgInfo.MsgId)
		err = triger_dao.MsgContentDao.Insert(sessCtx, &triger_dao.MsgContentDbItem{
			RecordId: recordId,
			TrigerId: msgInfo.TrigerId,
			Content:  string(msgInfo.Content),
		})
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return err
	}
	return nil
}
