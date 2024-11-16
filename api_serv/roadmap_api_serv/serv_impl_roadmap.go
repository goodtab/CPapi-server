//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/roadmap_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/admin_auth_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *RoadmapApiImpl) CreateRoadmap(ctx context.Context, req *roadmap_api.CreateRoadmapRequest) (*roadmap_api.CreateRoadmapResponse, error) {
	ownerType := roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
	ownerUserId := ""

	userSess, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if ok {
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER
		ownerUserId = userSess.UserId
	} else {
		adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
		if !ok {
			return &roadmap_api.CreateRoadmapResponse{
				Code:   roadmap_api.CreateRoadmapResponse_CODE_WRONG_SESSION,
				ErrMsg: "会话不存在",
			}, nil
		}
		if !adminSess.AuthOk {
			return &roadmap_api.CreateRoadmapResponse{
				Code:   roadmap_api.CreateRoadmapResponse_CODE_NOT_AUTH,
				ErrMsg: "未授权会话",
			}, nil
		}
		adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
		if err != nil {
			return nil, err
		}
		if !adminUserCfg.PermInfo.RoadmapPerm.Create {
			return &roadmap_api.CreateRoadmapResponse{
				Code:   roadmap_api.CreateRoadmapResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
		ownerUserId = adminSess.UserName
	}

	roadmapId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		dbItem := &roadmap_dao.RoadmapInfoDbItem{
			RoadmapId: roadmapId,
			BasicInfo: roadmap_dao.BasicRoadmapInfoDbItem{
				Title: req.BasicInfo.Title,
				Desc:  req.BasicInfo.Desc,
			},
			OwnerType:   uint32(ownerType),
			PubState:    false,
			HotValue:    0,
			OwnerUserId: ownerUserId,
			CreateTime:  nowTime,
			UpdateTime:  nowTime,
		}
		err = roadmap_dao.RoadmapInfoDao.Insert(sessCtx, dbItem)
		if err != nil {
			return nil, err
		}
		return &roadmap_api.CreateRoadmapResponse{
			Code:      roadmap_api.CreateRoadmapResponse_CODE_OK,
			RoadmapId: roadmapId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_api.CreateRoadmapResponse), nil
}

func (apiImpl *RoadmapApiImpl) ListRoadmap(ctx context.Context, req *roadmap_api.ListRoadmapRequest) (*roadmap_api.ListRoadmapResponse, error) {
	emptyList := []*roadmap_api.RoadmapInfo{}

	ownerType := roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
	ownerUserId := ""
	var roadmapPerm *admin_auth_api.RoadmapPerm

	userSess, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if ok {
		if req.ListParam.FilterByOwner {
			if req.ListParam.OwnerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER {
				//只能查看自己的路线图
				req.ListParam.FilterByOwnerUserId = true
				req.ListParam.OwnerUserId = userSess.UserId
			} else if req.ListParam.OwnerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN {
				//只能查看发布状态的路线图
				req.FilterByPubState = true
				req.PubState = true
			}
		} else {
			//只能查看发布状态的路线图
			req.FilterByPubState = true
			req.PubState = true
		}
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER
		ownerUserId = userSess.UserId
	} else {
		adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
		if !ok {
			return &roadmap_api.ListRoadmapResponse{
				Code:        roadmap_api.ListRoadmapResponse_CODE_WRONG_SESSION,
				ErrMsg:      "会话不存在",
				RoadmapList: emptyList,
			}, nil
		}
		if !adminSess.AuthOk {
			return &roadmap_api.ListRoadmapResponse{
				Code:        roadmap_api.ListRoadmapResponse_CODE_NOT_AUTH,
				ErrMsg:      "未授权会话",
				RoadmapList: emptyList,
			}, nil
		}
		adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
		if err != nil {
			return nil, err
		}
		if !adminUserCfg.PermInfo.RoadmapPerm.Read {
			return &roadmap_api.ListRoadmapResponse{
				Code:        roadmap_api.ListRoadmapResponse_CODE_NO_PERMISSION,
				ErrMsg:      "没有权限",
				RoadmapList: emptyList,
			}, nil
		}
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
		ownerUserId = adminSess.UserName
		roadmapPerm = adminUserCfg.PermInfo.RoadmapPerm
	}

	count, err := roadmap_dao.RoadmapInfoDao.Count(ctx, req.ListParam, req.FilterByPubState, req.PubState)
	if err != nil {
		return nil, err
	}
	roadmapItemList, err := roadmap_dao.RoadmapInfoDao.List(ctx, req.ListParam, req.FilterByPubState, req.PubState, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userIdList := []string{}
	for _, roadmapItem := range roadmapItemList {
		if roadmapItem.OwnerType == uint32(roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER) {
			userIdList = append(userIdList, roadmapItem.OwnerUserId)
		}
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
	infoList := []*roadmap_api.RoadmapInfo{}
	for _, roadmapItem := range roadmapItemList {
		userPerm := apiImpl.calcUserPerm(roadmapItem, ownerType, ownerUserId, roadmapPerm)
		info := roadmapItem.ToRoadmapInfo(userPerm)
		if roadmapItem.OwnerType == uint32(roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN) {
			if ownerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER {
				info.OwnerUserId = ""
			} else {
				info.OwnerDisplayName = info.OwnerUserId
			}
		} else {
			userItem, ok := userItemMap[roadmapItem.OwnerUserId]
			if ok {
				info.OwnerDisplayName = userItem.BasicInfo.DisplayName
				info.OwnerLogoUri = userItem.BasicInfo.LogoUri
			}
		}
		infoList = append(infoList, info)
	}

	return &roadmap_api.ListRoadmapResponse{
		Code:        roadmap_api.ListRoadmapResponse_CODE_OK,
		TotalCount:  count,
		RoadmapList: infoList,
	}, nil
}

func (apiImpl *RoadmapApiImpl) calcUserPerm(roadmapItem *roadmap_dao.RoadmapInfoDbItem, ownerType roadmap_api.ROADMAP_OWNER_TYPE, ownerUserId string, roadmapPerm *admin_auth_api.RoadmapPerm) *roadmap_api.UserPerm {
	userPerm := &roadmap_api.UserPerm{}
	if ownerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER {
		if ownerUserId == roadmapItem.OwnerUserId {
			userPerm.CanUpdate = true
			userPerm.CanRemove = true
		}
		if roadmapItem.PubState {
			userPerm.CanUpdate = false
			userPerm.CanRemove = false
		}
	} else if ownerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN {
		if roadmapPerm.UpdateContent && ownerUserId == roadmapItem.OwnerUserId {
			userPerm.CanUpdate = true
		}
		if roadmapPerm.Remove {
			userPerm.CanRemove = true
		}
	}
	return userPerm
}

func (apiImpl *RoadmapApiImpl) GetRoadmap(ctx context.Context, req *roadmap_api.GetRoadmapRequest) (*roadmap_api.GetRoadmapResponse, error) {
	emptyInfo := &roadmap_api.RoadmapInfo{
		BasicInfo: &roadmap_api.BasicRoadmapInfo{},
	}

	ownerType := roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
	ownerUserId := ""
	var roadmapPerm *admin_auth_api.RoadmapPerm

	userSess, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if ok {
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER
		ownerUserId = userSess.UserId
	} else {
		adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
		if !ok {
			return &roadmap_api.GetRoadmapResponse{
				Code:    roadmap_api.GetRoadmapResponse_CODE_WRONG_SESSION,
				ErrMsg:  "会话不存在",
				Roadmap: emptyInfo,
			}, nil
		}
		if !adminSess.AuthOk {
			return &roadmap_api.GetRoadmapResponse{
				Code:    roadmap_api.GetRoadmapResponse_CODE_NOT_AUTH,
				ErrMsg:  "未授权会话",
				Roadmap: emptyInfo,
			}, nil
		}
		adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
		if err != nil {
			return nil, err
		}
		if !adminUserCfg.PermInfo.RoadmapPerm.Read {
			return &roadmap_api.GetRoadmapResponse{
				Code:    roadmap_api.GetRoadmapResponse_CODE_NO_PERMISSION,
				ErrMsg:  "没有权限",
				Roadmap: emptyInfo,
			}, nil
		}
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
		ownerUserId = adminSess.UserName
		roadmapPerm = adminUserCfg.PermInfo.RoadmapPerm
	}

	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_api.GetRoadmapResponse{
			Code:    roadmap_api.GetRoadmapResponse_CODE_NO_ROADMAP,
			ErrMsg:  "路线图不存在",
			Roadmap: emptyInfo,
		}, nil
	}
	if ownerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER {
		//只能访问自己和公开的
		if !(roadmapItem.OwnerUserId == ownerUserId || roadmapItem.PubState) {
			return &roadmap_api.GetRoadmapResponse{
				Code:    roadmap_api.GetRoadmapResponse_CODE_NO_PERMISSION,
				ErrMsg:  "没有权限",
				Roadmap: emptyInfo,
			}, nil
		}
	}

	//获取用户信息
	userIdList := []string{}
	if roadmapItem.OwnerType == uint32(roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER) {
		userIdList = append(userIdList, roadmapItem.OwnerUserId)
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
	userPerm := apiImpl.calcUserPerm(roadmapItem, ownerType, ownerUserId, roadmapPerm)
	info := roadmapItem.ToRoadmapInfo(userPerm)
	if roadmapItem.OwnerType == uint32(roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN) {
		if ownerType == roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER {
			info.OwnerUserId = ""
		} else {
			info.OwnerDisplayName = info.OwnerUserId
		}
	} else {
		userItem, ok := userItemMap[roadmapItem.OwnerUserId]
		if ok {
			info.OwnerDisplayName = userItem.BasicInfo.DisplayName
			info.OwnerLogoUri = userItem.BasicInfo.LogoUri
		}
	}
	return &roadmap_api.GetRoadmapResponse{
		Code:    roadmap_api.GetRoadmapResponse_CODE_OK,
		Roadmap: info,
	}, nil
}

func (apiImpl *RoadmapApiImpl) UpdateRoadmap(ctx context.Context, req *roadmap_api.UpdateRoadmapRequest) (*roadmap_api.UpdateRoadmapResponse, error) {
	ownerType := roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
	ownerUserId := ""
	var roadmapPerm *admin_auth_api.RoadmapPerm

	userSess, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if ok {
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER
		ownerUserId = userSess.UserId
	} else {
		adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
		if !ok {
			return &roadmap_api.UpdateRoadmapResponse{
				Code:   roadmap_api.UpdateRoadmapResponse_CODE_WRONG_SESSION,
				ErrMsg: "会话不存在",
			}, nil
		}
		if !adminSess.AuthOk {
			return &roadmap_api.UpdateRoadmapResponse{
				Code:   roadmap_api.UpdateRoadmapResponse_CODE_NOT_AUTH,
				ErrMsg: "未授权会话",
			}, nil
		}
		adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
		if err != nil {
			return nil, err
		}
		if !adminUserCfg.PermInfo.RoadmapPerm.Read {
			return &roadmap_api.UpdateRoadmapResponse{
				Code:   roadmap_api.UpdateRoadmapResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
		ownerUserId = adminSess.UserName
		roadmapPerm = adminUserCfg.PermInfo.RoadmapPerm
	}

	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_api.UpdateRoadmapResponse{
			Code:   roadmap_api.UpdateRoadmapResponse_CODE_NO_ROADMAP,
			ErrMsg: "路线图不存在",
		}, nil
	}
	userPerm := apiImpl.calcUserPerm(roadmapItem, ownerType, ownerUserId, roadmapPerm)
	if !userPerm.CanUpdate {
		return &roadmap_api.UpdateRoadmapResponse{
			Code:   roadmap_api.UpdateRoadmapResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapInfoDao.UpdateBasicInfo(sessCtx, req.RoadmapId, &roadmap_dao.BasicRoadmapInfoDbItem{
			Title: req.BasicInfo.Title,
			Desc:  req.BasicInfo.Desc,
		}, nowTime)
		if err != nil {
			return nil, err
		}
		return &roadmap_api.UpdateRoadmapResponse{
			Code: roadmap_api.UpdateRoadmapResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_api.UpdateRoadmapResponse), nil
}

func (apiImpl *RoadmapApiImpl) UpdatePubState(ctx context.Context, req *roadmap_api.UpdatePubStateRequest) (*roadmap_api.UpdatePubStateResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_api.UpdatePubStateResponse{
			Code:   roadmap_api.UpdatePubStateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &roadmap_api.UpdatePubStateResponse{
			Code:   roadmap_api.UpdatePubStateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.RoadmapPerm.UpdatePubState {
		return &roadmap_api.UpdatePubStateResponse{
			Code:   roadmap_api.UpdatePubStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapInfoDao.UpdatePubState(sessCtx, req.RoadmapId, req.PubState)
		if err != nil {
			return nil, err
		}
		if !req.PubState {
			//清除用户访问记录
			err = roadmap_dao.AccessRecordDao.RemoveByRoadmap(sessCtx, req.RoadmapId)
			if err != nil {
				return nil, err
			}
		}
		return &roadmap_api.UpdatePubStateResponse{
			Code: roadmap_api.UpdatePubStateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_api.UpdatePubStateResponse), nil
}

func (apiImpl *RoadmapApiImpl) RemoveRoadmap(ctx context.Context, req *roadmap_api.RemoveRoadmapRequest) (*roadmap_api.RemoveRoadmapResponse, error) {
	ownerType := roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
	ownerUserId := ""
	var roadmapPerm *admin_auth_api.RoadmapPerm

	userSess, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if ok {
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_USER
		ownerUserId = userSess.UserId
	} else {
		adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
		if !ok {
			return &roadmap_api.RemoveRoadmapResponse{
				Code:   roadmap_api.RemoveRoadmapResponse_CODE_WRONG_SESSION,
				ErrMsg: "会话不存在",
			}, nil
		}
		if !adminSess.AuthOk {
			return &roadmap_api.RemoveRoadmapResponse{
				Code:   roadmap_api.RemoveRoadmapResponse_CODE_NOT_AUTH,
				ErrMsg: "未授权会话",
			}, nil
		}
		adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
		if err != nil {
			return nil, err
		}
		if !adminUserCfg.PermInfo.RoadmapPerm.Read {
			return &roadmap_api.RemoveRoadmapResponse{
				Code:   roadmap_api.RemoveRoadmapResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
		ownerType = roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN
		ownerUserId = adminSess.UserName
		roadmapPerm = adminUserCfg.PermInfo.RoadmapPerm
	}

	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_api.RemoveRoadmapResponse{
			Code: roadmap_api.RemoveRoadmapResponse_CODE_OK,
		}, nil
	}
	userPerm := apiImpl.calcUserPerm(roadmapItem, ownerType, ownerUserId, roadmapPerm)
	if !userPerm.CanRemove {
		return &roadmap_api.RemoveRoadmapResponse{
			Code:   roadmap_api.RemoveRoadmapResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapInfoDao.Remove(sessCtx, req.RoadmapId)
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.NodeDao.RemoveByRoadmap(sessCtx, req.RoadmapId)
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.EdgeDao.RemoveByRoadmap(sessCtx, req.RoadmapId)
		if err != nil {
			return nil, err
		}
		//清除用户访问记录
		err = roadmap_dao.AccessRecordDao.RemoveByRoadmap(sessCtx, req.RoadmapId)
		if err != nil {
			return nil, err
		}
		//清除节点状态
		err = roadmap_dao.StateDao.RemoveByRoadmap(sessCtx, req.RoadmapId)
		if err != nil {
			return nil, err
		}
		return &roadmap_api.RemoveRoadmapResponse{
			Code: roadmap_api.RemoveRoadmapResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_api.RemoveRoadmapResponse), nil
}

func (apiImpl *RoadmapApiImpl) ChangeRoadmapOwnerUser(ctx context.Context, req *roadmap_api.ChangeRoadmapOwnerUserRequest) (*roadmap_api.ChangeRoadmapOwnerUserResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code:   roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code:   roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.RoadmapPerm.ChangeOwner {
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code:   roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查路线图是否存在
	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code:   roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_NO_ROADMAP,
			ErrMsg: "路线图不存在",
		}, nil
	}
	if roadmapItem.OwnerType != uint32(roadmap_api.ROADMAP_OWNER_TYPE_ROADMAP_OWNER_ADMIN) {
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code:   roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "只能修改官方路线图",
		}, nil
	}
	//检查目标用户是否存在
	exist, err := dao.AdminUserDao.Exist(ctx, req.TargetUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code:   roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_NO_TARGET_USER,
			ErrMsg: "目标用户不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapInfoDao.UpdateOwnerUser(sessCtx, req.RoadmapId, req.TargetUserId)
		if err != nil {
			return nil, err
		}
		return &roadmap_api.ChangeRoadmapOwnerUserResponse{
			Code: roadmap_api.ChangeRoadmapOwnerUserResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_api.ChangeRoadmapOwnerUserResponse), nil
}
