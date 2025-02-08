//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_action_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/api_common"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/notices/notices_triger"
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
			ActionName:    req.ActionName,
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
			ExecCount:    0,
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
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_triger.CreateActionNotice{
		ProjectId: req.ProjectId,
		TrigerId:  req.TrigerId,
		ActionId:  actionId,
	})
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

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.GetResponse{
			Code:   project_triger_action_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Action: emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.GetResponse{
			Code:   project_triger_action_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Action: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.GetResponse{
			Code:   project_triger_action_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Action: emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	actionItem, err := triger_dao.ActionInfoDao.Get(ctx, req.TrigerId, req.ActionId)
	if err != nil {
		return &project_triger_action_api.GetResponse{
			Code:   project_triger_action_api.GetResponse_CODE_NO_ACTION,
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

	return &project_triger_action_api.GetResponse{
		Code:   project_triger_action_api.GetResponse_CODE_OK,
		Action: action,
	}, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) Remove(ctx context.Context, req *project_triger_action_api.RemoveRequest) (*project_triger_action_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.RemoveResponse{
			Code:   project_triger_action_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.RemoveResponse{
			Code:   project_triger_action_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.RemoveResponse{
			Code:   project_triger_action_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.RemoveResponse{
			Code:   project_triger_action_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.RemoveResponse{
				Code: project_triger_action_api.RemoveResponse_CODE_OK,
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.RemoveActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.RemoveResponse{
				Code:   project_triger_action_api.RemoveResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	exist, err := triger_dao.ActionInfoDao.Exist(ctx, req.TrigerId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_triger_action_api.RemoveResponse{
			Code: project_triger_action_api.RemoveResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.Remove(sessCtx, req.TrigerId, req.ActionId)
		if err != nil {
			return nil, err
		}
		err = triger_dao.ExecResultDao.RemoveByAction(sessCtx, req.TrigerId, req.ActionId)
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
		return &project_triger_action_api.RemoveResponse{
			Code: project_triger_action_api.RemoveResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_triger.RemoveActionNotice{
		ProjectId: req.ProjectId,
		TrigerId:  req.TrigerId,
		ActionId:  req.ActionId,
	})
	return ret.(*project_triger_action_api.RemoveResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateName(ctx context.Context, req *project_triger_action_api.UpdateNameRequest) (*project_triger_action_api.UpdateNameResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.UpdateNameResponse{
			Code:   project_triger_action_api.UpdateNameResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.UpdateNameResponse{
			Code:   project_triger_action_api.UpdateNameResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.UpdateNameResponse{
			Code:   project_triger_action_api.UpdateNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.UpdateNameResponse{
			Code:   project_triger_action_api.UpdateNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.UpdateNameResponse{
				Code:   project_triger_action_api.UpdateNameResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.UpdateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.UpdateNameResponse{
				Code:   project_triger_action_api.UpdateNameResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.UpdateName(sessCtx, req.TrigerId, req.ActionId, req.ActionName, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.UpdateNameResponse{
			Code: project_triger_action_api.UpdateNameResponse_CODE_OK,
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
	return ret.(*project_triger_action_api.UpdateNameResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateScript(ctx context.Context, req *project_triger_action_api.UpdateScriptRequest) (*project_triger_action_api.UpdateScriptResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.UpdateScriptResponse{
			Code:   project_triger_action_api.UpdateScriptResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.UpdateScriptResponse{
			Code:   project_triger_action_api.UpdateScriptResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.UpdateScriptResponse{
			Code:   project_triger_action_api.UpdateScriptResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.UpdateScriptResponse{
			Code:   project_triger_action_api.UpdateScriptResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.UpdateScriptResponse{
				Code:   project_triger_action_api.UpdateScriptResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.UpdateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.UpdateScriptResponse{
				Code:   project_triger_action_api.UpdateScriptResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.UpdateScript(sessCtx, req.TrigerId, req.ActionId, req.ScriptContent, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.UpdateScriptResponse{
			Code: project_triger_action_api.UpdateScriptResponse_CODE_OK,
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
	return ret.(*project_triger_action_api.UpdateScriptResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdatePerm(ctx context.Context, req *project_triger_action_api.UpdatePermRequest) (*project_triger_action_api.UpdatePermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.UpdatePermResponse{
			Code:   project_triger_action_api.UpdatePermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.UpdatePermResponse{
			Code:   project_triger_action_api.UpdatePermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.UpdatePermResponse{
			Code:   project_triger_action_api.UpdatePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.UpdatePermResponse{
			Code:   project_triger_action_api.UpdatePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.UpdatePermResponse{
				Code:   project_triger_action_api.UpdatePermResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.UpdateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.UpdatePermResponse{
				Code:   project_triger_action_api.UpdatePermResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	permData, err := proto.Marshal(req.Perm)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.UpdatePerm(sessCtx, req.TrigerId, req.ActionId, permData, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.UpdatePermResponse{
			Code: project_triger_action_api.UpdatePermResponse_CODE_OK,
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
	return ret.(*project_triger_action_api.UpdatePermResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateFilter(ctx context.Context, req *project_triger_action_api.UpdateFilterRequest) (*project_triger_action_api.UpdateFilterResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.UpdateFilterResponse{
			Code:   project_triger_action_api.UpdateFilterResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.UpdateFilterResponse{
			Code:   project_triger_action_api.UpdateFilterResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.UpdateFilterResponse{
			Code:   project_triger_action_api.UpdateFilterResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.UpdateFilterResponse{
			Code:   project_triger_action_api.UpdateFilterResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.UpdateFilterResponse{
				Code:   project_triger_action_api.UpdateFilterResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.UpdateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.UpdateFilterResponse{
				Code:   project_triger_action_api.UpdateFilterResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	filterData, err := proto.Marshal(req.Filter)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.UpdateFilter(sessCtx, req.TrigerId, req.ActionId, filterData, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.UpdateFilterResponse{
			Code: project_triger_action_api.UpdateFilterResponse_CODE_OK,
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
	return ret.(*project_triger_action_api.UpdateFilterResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateExtraAttrList(ctx context.Context, req *project_triger_action_api.UpdateExtraAttrListRequest) (*project_triger_action_api.UpdateExtraAttrListResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.UpdateExtraAttrListResponse{
			Code:   project_triger_action_api.UpdateExtraAttrListResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.UpdateExtraAttrListResponse{
			Code:   project_triger_action_api.UpdateExtraAttrListResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.UpdateExtraAttrListResponse{
			Code:   project_triger_action_api.UpdateExtraAttrListResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.UpdateExtraAttrListResponse{
			Code:   project_triger_action_api.UpdateExtraAttrListResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.UpdateExtraAttrListResponse{
				Code:   project_triger_action_api.UpdateExtraAttrListResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.UpdateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.UpdateExtraAttrListResponse{
				Code:   project_triger_action_api.UpdateExtraAttrListResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.UpdateExtraAttrList(sessCtx, req.TrigerId, req.ActionId, req.ExtraAttrList, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.UpdateExtraAttrListResponse{
			Code: project_triger_action_api.UpdateExtraAttrListResponse_CODE_OK,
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
	return ret.(*project_triger_action_api.UpdateExtraAttrListResponse), nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateExecOption(ctx context.Context, req *project_triger_action_api.UpdateExecOptionRequest) (*project_triger_action_api.UpdateExecOptionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_triger_action_api.UpdateExecOptionResponse{
			Code:   project_triger_action_api.UpdateExecOptionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_triger_action_api.UpdateExecOptionResponse{
			Code:   project_triger_action_api.UpdateExecOptionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_triger_action_api.UpdateExecOptionResponse{
			Code:   project_triger_action_api.UpdateExecOptionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_triger_action_api.UpdateExecOptionResponse{
			Code:   project_triger_action_api.UpdateExecOptionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		trigerItem, err := triger_dao.TrigerInfoDao.Get(ctx, req.ProjectId, req.TrigerId)
		if err != nil {
			return &project_triger_action_api.UpdateExecOptionResponse{
				Code:   project_triger_action_api.UpdateExecOptionResponse_CODE_NO_TRIGER,
				ErrMsg: "触发器不存在",
			}, nil
		}
		allow := false
		for _, cmpUserId := range trigerItem.Perm.UpdateActionUserIdList {
			if cmpUserId == sessionItem.UserId {
				allow = true
			}
		}
		if !allow {
			return &project_triger_action_api.UpdateExecOptionResponse{
				Code:   project_triger_action_api.UpdateExecOptionResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionInfoDao.UpdateExecOption(sessCtx, req.TrigerId, req.ActionId, triger_dao.ExecOptionDbItem{
			FiterByLabel: req.ExecOption.FiterByLabel,
			LableList:    req.ExecOption.LableList,
			AllExec:      req.ExecOption.AllExec,
		}, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_triger_action_api.UpdateExecOptionResponse{
			Code: project_triger_action_api.UpdateExecOptionResponse_CODE_OK,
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
	return ret.(*project_triger_action_api.UpdateExecOptionResponse), nil
}
