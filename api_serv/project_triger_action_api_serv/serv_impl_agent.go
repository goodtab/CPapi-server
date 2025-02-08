//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_action_api_serv

import (
	"context"
	"math"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
)

type ProjectTrigerActionAgentApiImpl struct {
	project_triger_action_api.UnimplementedProjectTrigerActionAgentApiServer
}

func (apiImpl *ProjectTrigerActionAgentApiImpl) Get(ctx context.Context, req *project_triger_action_api.AgentGetRequest) (*project_triger_action_api.AgentGetResponse, error) {
	emptyInfo := &project_triger_action_api.ActionInfo{
		Filter: &project_triger_action_api.ActionFilter{
			FilterItemList: []*project_triger_action_api.ActionFilterItem{},
		},
		Perm: &project_triger_action_api.ScriptPerm{
			FsPerm: &project_triger_action_api.ScriptFsPerm{
				AllowReadPathList:  []string{},
				DenyReadPathList:   []string{},
				AllowWritePathList: []string{},
				DenyWritePathList:  []string{},
			},
			NetPerm: &project_triger_action_api.ScriptNetPerm{
				AllowTargetList: []string{},
				DenyTargetList:  []string{},
			},
			EnvPerm: &project_triger_action_api.ScriptEnvPerm{
				AllowEnvList: []string{},
				DenyEnvList:  []string{},
			},
			SysPerm: &project_triger_action_api.ScriptSysPerm{},
			SubExecPerm: &project_triger_action_api.ScriptExecPerm{
				AllowProgList: []string{},
				DenyProgList:  []string{},
			},
		},
		ExtraAttrList: []string{},
		ExecOption: &project_triger_action_api.ExecOption{
			LableList: []string{},
		},
	}

	nowTime := time.Now().UnixMilli()
	if math.Abs(float64(nowTime-req.TimeStamp)) > 60*1000 {
		return &project_triger_action_api.AgentGetResponse{
			Code:   project_triger_action_api.AgentGetResponse_CODE_WRONG_TIME_STAMP,
			ErrMsg: "时间戳相差一分钟以上",
			Action: emptyInfo,
		}, nil
	}

	secretItem, err := triger_dao.AgentSecretDao.Get(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}

	sign := utils.SignTrigerAgent(req.TimeStamp, req.RandomStr, secretItem.Secret)
	if sign != req.Sign {
		return &project_triger_action_api.AgentGetResponse{
			Code:   project_triger_action_api.AgentGetResponse_CODE_WRONG_SIGN,
			ErrMsg: "错误的签名",
			Action: emptyInfo,
		}, nil
	}

	actionItem, err := triger_dao.ActionInfoDao.Get(ctx, req.TrigerId, req.ActionId)
	if err != nil {
		return &project_triger_action_api.AgentGetResponse{
			Code:   project_triger_action_api.AgentGetResponse_CODE_NO_ACTION,
			ErrMsg: "执行动作不存在",
			Action: emptyInfo,
		}, nil
	}
	//补充用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{actionItem.CreateUserId, actionItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//生成结果
	action, err := actionItem.ToActionInfo()
	if err != nil {
		return nil, err
	}
	createUser, ok := userItemMap[actionItem.CreateUserId]
	if ok {
		action.CreateDisplayName = createUser.BasicInfo.DisplayName
		action.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[actionItem.UpdateUserId]
	if ok {
		action.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		action.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}

	return &project_triger_action_api.AgentGetResponse{
		Code:   project_triger_action_api.AgentGetResponse_CODE_OK,
		Action: action,
	}, nil
}
