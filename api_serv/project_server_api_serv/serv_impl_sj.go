//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_server_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_server_api"
	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectServerApiImpl) GenSjJoinToken(ctx context.Context, req *project_server_api.GenSjJoinTokenRequest) (*project_server_api.GenSjJoinTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_server_api.GenSjJoinTokenResponse{
			Code:   project_server_api.GenSjJoinTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_server_api.GenSjJoinTokenResponse{
			Code:   project_server_api.GenSjJoinTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_server_api.GenSjJoinTokenResponse{
			Code:   project_server_api.GenSjJoinTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_server_api.GenSjJoinTokenResponse{
			Code:   project_server_api.GenSjJoinTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_server_api.GenSjJoinTokenResponse{
			Code:   project_server_api.GenSjJoinTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	for {
		token := uniuri.NewLen(64)
		_, ok = dao.CacheDao.GetSjJoinToken(ctx, token)
		if ok {
			time.Sleep(1 * time.Second)
			continue
		}
		err = dao.CacheDao.SetSjJoinToken(ctx, &dao.SjJoinTokenDbItem{
			SjJoinToken: token,
			ProjectId:   req.ProjectId,
		})
		if err != nil {
			return nil, err
		}
		return &project_server_api.GenSjJoinTokenResponse{
			Code:  project_server_api.GenSjJoinTokenResponse_CODE_OK,
			Token: token,
		}, nil
	}

}

func (apiImpl *ProjectServerApiImpl) GenSjAccessToken(ctx context.Context, req *project_server_api.GenSjAccessTokenRequest) (*project_server_api.GenSjAccessTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_server_api.GenSjAccessTokenResponse{
			Code:   project_server_api.GenSjAccessTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_server_api.GenSjAccessTokenResponse{
			Code:   project_server_api.GenSjAccessTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_server_api.GenSjAccessTokenResponse{
			Code:   project_server_api.GenSjAccessTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	isAdmin := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		isAdmin = true
	}
	userInfo, err := user_dao.UserInfoDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	for {
		token := uniuri.NewLen(64)
		_, ok = dao.CacheDao.GetSjAccessToken(ctx, token)
		if ok {
			time.Sleep(1 * time.Second)
			continue
		}
		err = dao.CacheDao.SetSjAccessToken(ctx, &dao.SjAccessTokenDbItem{
			SjAccessToken:     token,
			ProjectId:         req.ProjectId,
			MemberUserId:      sessionItem.UserId,
			MemberDisplayName: userInfo.BasicInfo.DisplayName,
			MemberLogoUri:     userInfo.BasicInfo.LogoUri,
			MemberIsAdmin:     isAdmin,
		})
		if err != nil {
			return nil, err
		}
		return &project_server_api.GenSjAccessTokenResponse{
			Code:  project_server_api.GenSjAccessTokenResponse_CODE_OK,
			Token: token,
		}, nil
	}
}

func (apiImpl *ProjectServerApiImpl) JoinBySjJoinToken(ctx context.Context, req *project_server_api.JoinBySjJoinTokenRequest) (*project_server_api.JoinBySjJoinTokenResponse, error) {
	joinItem, ok := dao.CacheDao.GetSjJoinToken(ctx, req.SjToken)
	if !ok {
		return &project_server_api.JoinBySjJoinTokenResponse{
			Code:   project_server_api.JoinBySjJoinTokenResponse_CODE_WRONG_TOKEN,
			ErrMsg: "访问令牌不存在",
		}, nil
	}
	serverId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.ServerDao.Insert(sessCtx, &project_dao.ServerInfoDbItem{
			ServerId:  serverId,
			ProjectId: joinItem.ProjectId,
			BasicInfo: project_dao.BasicServerInfoDbItem{
				ServerName:       req.ServerName,
				ServerType:       uint32(project_server_api.SERVER_TYPE_SERVER_TYPE_OPEN_SEA_JELLY),
				AddrList:         []string{req.ServerAddr},
				ExternServerType: 0,
			},
			CreateTime: nowTime,
			UpdateTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_server_api.JoinBySjJoinTokenResponse{
			Code:      project_server_api.JoinBySjJoinTokenResponse_CODE_OK,
			ServerId:  serverId,
			ProjectId: joinItem.ProjectId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_server_api.JoinBySjJoinTokenResponse), nil
}

func (apiImpl *ProjectServerApiImpl) QueryBySjAccessToken(ctx context.Context, req *project_server_api.QueryBySjAccessTokenRequest) (*project_server_api.QueryBySjAccessTokenResponse, error) {
	accessToken, ok := dao.CacheDao.GetSjAccessToken(ctx, req.SjToken)
	if !ok {
		return &project_server_api.QueryBySjAccessTokenResponse{
			Code:   project_server_api.QueryBySjAccessTokenResponse_CODE_WRONG_TOKEN,
			ErrMsg: "访问令牌不存在",
		}, nil
	}

	return &project_server_api.QueryBySjAccessTokenResponse{
		Code:              project_server_api.QueryBySjAccessTokenResponse_CODE_OK,
		ProjectId:         accessToken.ProjectId,
		MemberUserId:      accessToken.MemberUserId,
		MemberDisplayName: accessToken.MemberDisplayName,
		MemberLogoUri:     accessToken.MemberLogoUri,
		MemberIsAdmin:     accessToken.MemberIsAdmin,
	}, nil
}
