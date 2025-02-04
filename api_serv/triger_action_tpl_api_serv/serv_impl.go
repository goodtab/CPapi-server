//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_tpl_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_tpl_api"
)

type TrigerActionTplApiImpl struct {
	triger_action_tpl_api.UnimplementedTrigerActionTplApiServer
}

func (apiImpl *TrigerActionTplApiImpl) List(ctx context.Context, req *triger_action_tpl_api.ListRequest) (*triger_action_tpl_api.ListResponse, error) {
	count, err := triger_dao.ActionTplInfoDao.Count(ctx, req.FilterByTrigerTypeId, req.TrigerTypeIdList)
	if err != nil {
		return nil, err
	}
	tplItemList, err := triger_dao.ActionTplInfoDao.List(ctx, req.FilterByTrigerTypeId, req.TrigerTypeIdList, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	simpleInfoList := []*triger_action_tpl_api.SimpleActionTplInfo{}
	for _, tplItem := range tplItemList {
		simpleInfoList = append(simpleInfoList, &triger_action_tpl_api.SimpleActionTplInfo{
			ActionTplId:   tplItem.ActionTplId,
			ActionTplName: tplItem.ActionTplName,
		})
	}

	return &triger_action_tpl_api.ListResponse{
		Code:                triger_action_tpl_api.ListResponse_CODE_OK,
		TotalCount:          count,
		SimpleActionTplList: simpleInfoList,
	}, nil
}

func (apiImpl *TrigerActionTplApiImpl) Get(ctx context.Context, req *triger_action_tpl_api.GetRequst) (*triger_action_tpl_api.GetResponse, error) {
	emptyInfo := &triger_action_tpl_api.ActionTplInfo{
		TrigerTypeIdList: []string{},
		Filter: &triger_action_tpl_api.ActionFilter{
			FilterItemList: []*triger_action_tpl_api.ActionFilterItem{},
		},
		Perm: &triger_action_tpl_api.ScriptPerm{
			FsPerm: &triger_action_tpl_api.ScriptFsPerm{
				AllowReadPathList:  []string{},
				DenyReadPathList:   []string{},
				AllowWritePathList: []string{},
				DenyWritePathList:  []string{},
			},
			NetPerm: &triger_action_tpl_api.ScriptNetPerm{
				AllowTargetList: []string{},
				DenyTargetList:  []string{},
			},
			EnvPerm: &triger_action_tpl_api.ScriptEnvPerm{
				AllowEnvList: []string{},
				DenyEnvList:  []string{},
			},
			SysPerm: &triger_action_tpl_api.ScriptSysPerm{},
			SubExecPerm: &triger_action_tpl_api.ScriptExecPerm{
				AllowProgList: []string{},
				DenyProgList:  []string{},
			},
		},
		ExtraAttrDefineList: []*triger_action_tpl_api.ExtraAttrDefine{},
	}

	tplItem, err := triger_dao.ActionTplInfoDao.Get(ctx, req.ActionTplId)
	if err != nil {
		return &triger_action_tpl_api.GetResponse{
			Code:      triger_action_tpl_api.GetResponse_CODE_NO_ACTION_TPL,
			ErrMsg:    "执行动作模板不存在",
			ActionTpl: emptyInfo,
		}, nil
	}
	actionTpl, err := tplItem.ToActionTplInfo()
	if err != nil {
		return nil, err
	}
	return &triger_action_tpl_api.GetResponse{
		Code:      triger_action_tpl_api.GetResponse_CODE_OK,
		ActionTpl: actionTpl,
	}, nil
}
