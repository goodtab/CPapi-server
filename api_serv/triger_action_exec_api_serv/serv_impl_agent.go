//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_exec_api_serv

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/notice_serv"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type TrigerActionExecAgentApiImpl struct {
	triger_action_exec_api.UnimplementedTrigerActionExecAgentApiServer
}

func (apiImpl *TrigerActionExecAgentApiImpl) GetTime(ctx context.Context, req *triger_action_exec_api.AgentGetTimeRequest) (*triger_action_exec_api.AgentGetTimeResponse, error) {
	nowTime := time.Now().UnixMilli()
	return &triger_action_exec_api.AgentGetTimeResponse{
		TimeStamp: nowTime,
	}, nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) Join(ctx context.Context, req *triger_action_exec_api.AgentJoinRequest) (*triger_action_exec_api.AgentJoinResponse, error) {
	nowTime := time.Now().UnixMilli()
	if math.Abs(float64(nowTime-req.TimeStamp)) > 60*1000 {
		return &triger_action_exec_api.AgentJoinResponse{
			Code:   triger_action_exec_api.AgentJoinResponse_CODE_WRONG_TIME_STAMP,
			ErrMsg: "时间相差超过一分钟",
		}, nil
	}
	secretItem, err := triger_dao.AgentSecretDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &triger_action_exec_api.AgentJoinResponse{
			Code:   triger_action_exec_api.AgentJoinResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	sign := utils.SignTrigerAgent(req.TimeStamp, req.RandomStr, secretItem.Secret)
	if sign != req.Sign {
		return &triger_action_exec_api.AgentJoinResponse{
			Code:   triger_action_exec_api.AgentJoinResponse_CODE_WRONG_SIGN,
			ErrMsg: "错误的签名",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err := triger_dao.AgentInfoDao.Exist(sessCtx, req.ProjectId, req.AgentId)
		if err != nil {
			return nil, err
		}
		if exist {
			err = triger_dao.AgentInfoDao.UpdateBasic(sessCtx, req.ProjectId, req.AgentId, req.LabelList, req.Hostname)
			if err != nil {
				return nil, err
			}
		} else {
			err = triger_dao.AgentInfoDao.Insert(sessCtx, &triger_dao.ExecAgentInfoDbItem{
				AgentId:      req.AgentId,
				ProjectId:    req.ProjectId,
				LabelList:    req.LabelList,
				Hostname:     req.Hostname,
				LastExecTime: 0,
				LastWaitTime: 0,
			})
			if err != nil {
				return nil, err
			}
		}
		return &triger_action_exec_api.AgentJoinResponse{
			Code: triger_action_exec_api.AgentJoinResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_exec_api.AgentJoinResponse), nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) WaitExec(req *triger_action_exec_api.AgentWaitExecRequest, s triger_action_exec_api.TrigerActionExecAgentApi_WaitExecServer) error {
	nowTime := time.Now().UnixMilli()
	if math.Abs(float64(nowTime-req.TimeStamp)) > 60*1000 {
		err := s.Send(&triger_action_exec_api.AgentWaitExecResponse{
			Code:     triger_action_exec_api.AgentWaitExecResponse_CODE_WRONG_TIME_STAMP,
			ErrMsg:   "时间相差超过一分钟",
			AttrList: []string{},
		})
		return err
	}
	secretItem, err := triger_dao.AgentSecretDao.Get(s.Context(), req.ProjectId)
	if err != nil {
		err2 := s.Send(&triger_action_exec_api.AgentWaitExecResponse{
			Code:     triger_action_exec_api.AgentWaitExecResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			AttrList: []string{},
		})
		return err2
	}
	sign := utils.SignTrigerAgent(req.TimeStamp, req.RandomStr, secretItem.Secret)
	if sign != req.Sign {
		err := s.Send(&triger_action_exec_api.AgentWaitExecResponse{
			Code:     triger_action_exec_api.AgentWaitExecResponse_CODE_WRONG_SIGN,
			ErrMsg:   "错误的签名",
			AttrList: []string{},
		})
		return err
	}

	subCh, err := notice_serv.SubscribeToTrigerAgent(s.Context(), req.ProjectId, req.AgentId)
	if err != nil {
		return err
	}
	defer subCh.Close()

	msgCh := subCh.Channel()
	for {
		select {
		case msg := <-msgCh:
			notice := &notice_serv.TrigerAgentNotice{}
			err = json.Unmarshal([]byte(msg.Payload), notice)
			if err != nil {
				continue
			}
			err = s.Send(&triger_action_exec_api.AgentWaitExecResponse{
				Code:     triger_action_exec_api.AgentWaitExecResponse_CODE_OK,
				TrigerId: notice.TrigerId,
				ActionId: notice.ActionId,
				ExecId:   notice.ExecId,
				MsgId:    notice.MsgId,
				AttrList: notice.AttrList,
			})
			if err != nil {
				return err
			}
		case <-time.After(10 * time.Minute):
			return nil
		}
	}
}

func (apiImpl *TrigerActionExecAgentApiImpl) BeginExec(ctx context.Context, req *triger_action_exec_api.AgentBeginExecRequest) (*triger_action_exec_api.AgentBeginExecResponse, error) {
	nowTime := time.Now().UnixMilli()
	if math.Abs(float64(nowTime-req.TimeStamp)) > 60*1000 {
		return &triger_action_exec_api.AgentBeginExecResponse{
			Code:   triger_action_exec_api.AgentBeginExecResponse_CODE_WRONG_TIME_STAMP,
			ErrMsg: "时间相差超过一分钟",
		}, nil
	}
	secretItem, err := triger_dao.AgentSecretDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &triger_action_exec_api.AgentBeginExecResponse{
			Code:   triger_action_exec_api.AgentBeginExecResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	sign := utils.SignTrigerAgent(req.TimeStamp, req.RandomStr, secretItem.Secret)
	if sign != req.Sign {
		return &triger_action_exec_api.AgentBeginExecResponse{
			Code:   triger_action_exec_api.AgentBeginExecResponse_CODE_WRONG_SIGN,
			ErrMsg: "错误的签名",
		}, nil
	}

	exist, err := triger_dao.ExecResultDao.Exist(ctx, req.TrigerId, req.ActionId, req.MsgId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &triger_action_exec_api.AgentBeginExecResponse{
			Code: triger_action_exec_api.AgentBeginExecResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ExecResultDao.Insert(sessCtx, &triger_dao.ExecResultInfoDbItem{
			ExecId:     req.ExecId,
			AgentId:    req.AgentId,
			TrigerId:   req.TrigerId,
			ActionId:   req.ActionId,
			MsgId:      req.MsgId,
			BeginTime:  nowTime,
			HasEndtime: false,
			EndTime:    0,
			Success:    false,
			LogContent: "",
		})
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
		return &triger_action_exec_api.AgentBeginExecResponse{
			Code: triger_action_exec_api.AgentBeginExecResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_exec_api.AgentBeginExecResponse), nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) EndExec(ctx context.Context, req *triger_action_exec_api.AgentEndExecRequest) (*triger_action_exec_api.AgentEndExecResponse, error) {
	nowTime := time.Now().UnixMilli()
	if math.Abs(float64(nowTime-req.TimeStamp)) > 60*1000 {
		return &triger_action_exec_api.AgentEndExecResponse{
			Code:   triger_action_exec_api.AgentEndExecResponse_CODE_WRONG_TIME_STAMP,
			ErrMsg: "时间相差超过一分钟",
		}, nil
	}
	secretItem, err := triger_dao.AgentSecretDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &triger_action_exec_api.AgentEndExecResponse{
			Code:   triger_action_exec_api.AgentEndExecResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	sign := utils.SignTrigerAgent(req.TimeStamp, req.RandomStr, secretItem.Secret)
	if sign != req.Sign {
		return &triger_action_exec_api.AgentEndExecResponse{
			Code:   triger_action_exec_api.AgentEndExecResponse_CODE_WRONG_SIGN,
			ErrMsg: "错误的签名",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ExecResultDao.UpdateResult(sessCtx, req.TrigerId, req.ActionId, req.MsgId, req.ExecId, nowTime, req.Success, req.LogContent)
		if err != nil {
			return nil, err
		}
		return &triger_action_exec_api.AgentEndExecResponse{
			Code: triger_action_exec_api.AgentEndExecResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_exec_api.AgentEndExecResponse), nil
}
