//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_exec_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/api_common"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/notices/notices_triger"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
	"github.com/dchest/uniuri"
	"go.mongodb.org/mongo-driver/mongo"
)

type TrigerActionExecApiImpl struct {
	triger_action_exec_api.UnimplementedTrigerActionExecApiServer
}

func (apiIMpl *TrigerActionExecApiImpl) GetAgentSecret(ctx context.Context, req *triger_action_exec_api.GetAgentSecretRequest) (*triger_action_exec_api.GetAgentSecretResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_exec_api.GetAgentSecretResponse{
			Code:   triger_action_exec_api.GetAgentSecretResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &triger_action_exec_api.GetAgentSecretResponse{
			Code:   triger_action_exec_api.GetAgentSecretResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &triger_action_exec_api.GetAgentSecretResponse{
			Code:   triger_action_exec_api.GetAgentSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &triger_action_exec_api.GetAgentSecretResponse{
			Code:   triger_action_exec_api.GetAgentSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	secretItem, err := triger_dao.AgentSecretDao.Get(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}

	return &triger_action_exec_api.GetAgentSecretResponse{
		Code:   triger_action_exec_api.GetAgentSecretResponse_CODE_OK,
		Secret: secretItem.Secret,
	}, nil
}

func (apiIMpl *TrigerActionExecApiImpl) ResetAgentSecret(ctx context.Context, req *triger_action_exec_api.ResetAgentSecretRequest) (*triger_action_exec_api.ResetAgentSecretResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_exec_api.ResetAgentSecretResponse{
			Code:   triger_action_exec_api.ResetAgentSecretResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &triger_action_exec_api.ResetAgentSecretResponse{
			Code:   triger_action_exec_api.ResetAgentSecretResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &triger_action_exec_api.ResetAgentSecretResponse{
			Code:   triger_action_exec_api.ResetAgentSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &triger_action_exec_api.ResetAgentSecretResponse{
			Code:   triger_action_exec_api.ResetAgentSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &triger_action_exec_api.ResetAgentSecretResponse{
			Code:   triger_action_exec_api.ResetAgentSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	secret := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.AgentSecretDao.Update(sessCtx, &triger_dao.AgentSecretDbItem{
			ProjectId: req.ProjectId,
			Secret:    secret,
		})
		if err != nil {
			return nil, err
		}
		return &triger_action_exec_api.ResetAgentSecretResponse{
			Code: triger_action_exec_api.ResetAgentSecretResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_exec_api.ResetAgentSecretResponse), nil
}

func (apiIMpl *TrigerActionExecApiImpl) ListAgent(ctx context.Context, req *triger_action_exec_api.ListAgentRequest) (*triger_action_exec_api.ListAgentResponse, error) {
	emptyList := []*triger_action_exec_api.ExecAgentInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_exec_api.ListAgentResponse{
			Code:      triger_action_exec_api.ListAgentResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			AgentList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &triger_action_exec_api.ListAgentResponse{
			Code:      triger_action_exec_api.ListAgentResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			AgentList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &triger_action_exec_api.ListAgentResponse{
			Code:      triger_action_exec_api.ListAgentResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			AgentList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	agentItemList, err := triger_dao.AgentInfoDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	agentList := []*triger_action_exec_api.ExecAgentInfo{}
	for _, agentItem := range agentItemList {
		agent := agentItem.ToExecAgentInfo()
		agentList = append(agentList, agent)
	}

	return &triger_action_exec_api.ListAgentResponse{
		Code:      triger_action_exec_api.ListAgentResponse_CODE_OK,
		AgentList: agentList,
	}, nil
}

func (apiIMpl *TrigerActionExecApiImpl) GetAgent(ctx context.Context, req *triger_action_exec_api.GetAgentRequest) (*triger_action_exec_api.GetAgentResponse, error) {
	emptyInfo := &triger_action_exec_api.ExecAgentInfo{
		LabelList: []string{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_exec_api.GetAgentResponse{
			Code:   triger_action_exec_api.GetAgentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Agent:  emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &triger_action_exec_api.GetAgentResponse{
			Code:   triger_action_exec_api.GetAgentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Agent:  emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &triger_action_exec_api.GetAgentResponse{
			Code:   triger_action_exec_api.GetAgentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Agent:  emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	agentItem, err := triger_dao.AgentInfoDao.Get(ctx, req.ProjectId, req.AgentId)
	if err != nil {
		return &triger_action_exec_api.GetAgentResponse{
			Code:   triger_action_exec_api.GetAgentResponse_CODE_NO_AGENT,
			ErrMsg: "执行器不存在",
			Agent:  emptyInfo,
		}, nil
	}

	return &triger_action_exec_api.GetAgentResponse{
		Code:  triger_action_exec_api.GetAgentResponse_CODE_OK,
		Agent: agentItem.ToExecAgentInfo(),
	}, nil
}

func (apiIMpl *TrigerActionExecApiImpl) ListExecResult(ctx context.Context, req *triger_action_exec_api.ListExecResultRequest) (*triger_action_exec_api.ListExecResultResponse, error) {
	emptyList := []*triger_action_exec_api.ExecResultInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_exec_api.ListExecResultResponse{
			Code:       triger_action_exec_api.ListExecResultResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ResultList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &triger_action_exec_api.ListExecResultResponse{
			Code:       triger_action_exec_api.ListExecResultResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			ResultList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &triger_action_exec_api.ListExecResultResponse{
			Code:       triger_action_exec_api.ListExecResultResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			ResultList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := triger_dao.ExecResultDao.Count(ctx, req.TrigerId, req.FilterType, req.FilterTargetId)
	if err != nil {
		return nil, err
	}
	resultItemList, err := triger_dao.ExecResultDao.List(ctx, req.TrigerId, req.FilterType, req.FilterTargetId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	resultList := []*triger_action_exec_api.ExecResultInfo{}
	for _, resultItem := range resultItemList {
		resultList = append(resultList, resultItem.ToExecResultInfo())
	}

	return &triger_action_exec_api.ListExecResultResponse{
		Code:       triger_action_exec_api.ListExecResultResponse_CODE_OK,
		TotalCount: count,
		ResultList: resultList,
	}, nil
}

func (apiIMpl *TrigerActionExecApiImpl) RemoveExecResult(ctx context.Context, req *triger_action_exec_api.RemoveExecResultRequest) (*triger_action_exec_api.RemoveExecResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code:   triger_action_exec_api.RemoveExecResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code:   triger_action_exec_api.RemoveExecResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code:   triger_action_exec_api.RemoveExecResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code:   triger_action_exec_api.RemoveExecResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code:   triger_action_exec_api.RemoveExecResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := triger_dao.ExecResultDao.Exist(ctx, req.TrigerId, req.ActionId, req.MsgId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code: triger_action_exec_api.RemoveExecResultResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ExecResultDao.Remove(sessCtx, req.TrigerId, req.ActionId, req.MsgId, req.ExecId)
		if err != nil {
			return nil, err
		}
		countByAction, err := triger_dao.ExecResultDao.Count(sessCtx, req.TrigerId, triger_action_exec_api.LIST_FILTER_TYPE_LIST_FILTER_BY_ACTION, req.ActionId)
		if err != nil {
			return nil, err
		}
		err = triger_dao.ActionInfoDao.UpdateExecCount(sessCtx, req.TrigerId, req.ActionId, countByAction)
		if err != nil {
			return nil, err
		}
		countByMsg, err := triger_dao.ExecResultDao.Count(sessCtx, req.TrigerId, triger_action_exec_api.LIST_FILTER_TYPE_LIST_FILTER_BY_MSG, req.MsgId)
		if err != nil {
			return nil, err
		}
		err = triger_dao.MsgIndexDao.UpdateExecCount(sessCtx, req.TrigerId, req.MsgId, countByMsg)
		if err != nil {
			return nil, err
		}
		return &triger_action_exec_api.RemoveExecResultResponse{
			Code: triger_action_exec_api.RemoveExecResultResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_triger.UpdateActionNotice{
		ProjectId: req.ProjectId,
		TrigerId:  req.TrigerId,
		ActionId:  req.ActionId,
	})
	//TODO 发送消息变更通知
	return ret.(*triger_action_exec_api.RemoveExecResultResponse), nil
}
