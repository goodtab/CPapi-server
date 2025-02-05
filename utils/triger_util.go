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

	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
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
