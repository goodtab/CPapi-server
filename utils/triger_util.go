//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package utils

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/notice_serv"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

func SignTrigerAgent(timeStamp int64, randomStr, secret string) string {
	toSignStr := fmt.Sprintf("%d%s%s", timeStamp, randomStr, secret)
	h := sha1.New()
	h.Write([]byte(toSignStr))
	resData := h.Sum(nil)
	return strings.ToLower(hex.EncodeToString(resData))
}

func SendMsgToAgentList(ctx context.Context, projectId string, msgInfo *project_triger_api.TrigerMsgInfo, actionItem *triger_dao.ActionInfoDbItem,
	agentItemList []*triger_dao.ExecAgentInfoDbItem, logger *zap.Logger) {
	filter := &project_triger_action_api.ActionFilter{}
	err := proto.Unmarshal(actionItem.FilterData, filter)
	if err != nil {
		if logger != nil {
			logger.Error("marshal filter failed", zap.Error(err))
		}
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
			sendMsgToAgent(ctx, projectId, agentItem.AgentId, actionItem.ActionId, msgInfo)
		}
	} else {
		n := rand.Intn(len(newAgentItemList))
		sendMsgToAgent(ctx, projectId, newAgentItemList[n].AgentId, actionItem.ActionId, msgInfo)
	}
}

func sendMsgToAgent(ctx context.Context, projectId, agentId, actionId string, msgInfo *project_triger_api.TrigerMsgInfo) {
	execId := uuid.NewString()
	for i := 0; i < 10; i++ {
		exist, err := triger_dao.ExecResultDao.Exist(ctx, msgInfo.TrigerId, actionId, msgInfo.MsgId, execId)
		if err != nil {
			time.Sleep(10 * time.Second)
			continue
		}
		if exist {
			break
		}
		notice_serv.PublishToTrigerAgent(projectId, agentId, &notice_serv.TrigerAgentNotice{
			TrigerId: msgInfo.TrigerId,
			ActionId: actionId,
			ExecId:   execId,
			MsgId:    msgInfo.MsgId,
			AttrList: msgInfo.AttrList,
		})
		time.Sleep(10 * time.Second)
		continue
	}
}
