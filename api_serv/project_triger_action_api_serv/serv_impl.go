//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_action_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
)

type ProjectTrigerActionApiImpl struct {
	project_triger_action_api.UnimplementedProjectTrigerActionApiServer
}

func (apiImpl *ProjectTrigerActionApiImpl) Create(ctx context.Context, req *project_triger_action_api.CreateRequest) (*project_triger_action_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.CreateResponse{
			Code:   project_triger_action_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.CreateResponse{
			Code:   project_triger_action_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.CreateResponse{
			Code:   project_triger_action_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.CreateResponse{
			Code:   project_triger_action_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.CreateResponse{
				Code:   project_triger_action_api.CreateResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.CreateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.CreateResponse{
				Code:   project_triger_action_api.CreateResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	nowTime := time.Now().UnixMilli()
	actionId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		filterData, err := proto.Marshal(req.Filter)
		if err != nil {
			return nil, err
		}
		permData, err := proto.Marshal(req.Perm)
		if err != nil {
			return nil, err
		}
		err = triger_dao.ActionInfoDao.Insert(sessCtx, &triger_dao.ActionInfoDbItem{
			ActionId:      actionId,
			ActionName:    "xx", //FIXME
			TrigerId:      req.TrigerId,
			FilterData:    filterData,
			PermData:      permData,
			ScriptContent: req.ScriptContent,
			ExtraAttrList: req.ExtraAttrList,
			ExecOption: triger_dao.ExecOptionDbItem{
				FiterByLabel: req.ExecOption.FiterByLabel,
				LableList:    req.ExecOption.LableList,
				AllExec:      req.ExecOption.AllExec,
			},
			CreateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		count, err := triger_dao.ActionInfoDao.Count(sessCtx, req.TrigerId)
		if err != nil {
			return nil, err
		}
		err = triger_dao.TrigerInfoDao.UpdateActionCount(sessCtx, req.ProjectId, req.TrigerId, count, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.CreateResponse{
			Code:     project_triger_action_api.CreateResponse_CODE_OK,
			ActionId: actionId,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*project_triger_action_api.CreateResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) List(ctx context.Context, req *project_triger_action_api.ListRequest) (*project_triger_action_api.ListResponse, error) {
	emptyList := []*project_triger_action_api.ActionInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.ListResponse{
			Code:       project_triger_action_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ActionList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.ListResponse{
			Code:       project_triger_action_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			ActionList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.ListResponse{
			Code:       project_triger_action_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			ActionList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := triger_dao.ActionInfoDao.Count(ctx, req.TrigerId)
	if err != nil {
		return nil, err
	}
	actionItemList, err := triger_dao.ActionInfoDao.List(ctx, req.TrigerId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{}
	for _, actionItem := range actionItemList {
		userIdList = append(userIdList, actionItem.CreateUserId)
		userIdList = append(userIdList, actionItem.UpdateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//生成结果
	actionList := []*project_triger_action_api.ActionInfo{}
	for _, actionItem := range actionItemList {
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
		actionList = append(actionList, action)
	}
	return &project_triger_action_api.ListResponse{
		Code:       project_triger_action_api.ListResponse_CODE_OK,
		TotalCount: count,
		ActionList: actionList,
	}, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) Get(ctx context.Context, req *project_triger_action_api.GetRequest) (*project_triger_action_api.GetResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) Remove(ctx context.Context, req *project_triger_action_api.RemoveRequest) (*project_triger_action_api.RemoveResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateScript(ctx context.Context, req *project_triger_action_api.UpdateScriptRequest) (*project_triger_action_api.UpdateScriptResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdatePerm(ctx context.Context, req *project_triger_action_api.UpdatePermRequest) (*project_triger_action_api.UpdatePermResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateFilter(ctx context.Context, req *project_triger_action_api.UpdateFilterRequest) (*project_triger_action_api.UpdateFilterResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateExtraAttrList(ctx context.Context, req *project_triger_action_api.UpdateExtraAttrListRequest) (*project_triger_action_api.UpdateExtraAttrListResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateExecOption(ctx context.Context, req *project_triger_action_api.UpdateExecOptionRequest) (*project_triger_action_api.UpdateExecOptionResponse, error) {
	//TODO
	return nil, nil
}
