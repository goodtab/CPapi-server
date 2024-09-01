//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_share_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/issue_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/requirement_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_issue_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProjectShareApiImpl struct {
	project_share_api.UnimplementedProjectShareApiServer
}

func (apiImpl *ProjectShareApiImpl) CreateShare(ctx context.Context, req *project_share_api.CreateShareRequest) (*project_share_api.CreateShareResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_share_api.CreateShareResponse{
			Code:   project_share_api.CreateShareResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_share_api.CreateShareResponse{
			Code:   project_share_api.CreateShareResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_share_api.CreateShareResponse{
			Code:   project_share_api.CreateShareResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_share_api.CreateShareResponse{
			Code:   project_share_api.CreateShareResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查目标是否存在

	if req.TargetType == project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN {
		entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.TargetId, req.ProjectId)
		if err != nil {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
		if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT) {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
	} else if req.TargetType == project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_DOC {
		entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.TargetId, req.ProjectId)
		if err != nil {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
		if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
	} else if req.TargetType == project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BOARD {
		entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.TargetId, req.ProjectId)
		if err != nil {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
		if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_BOARD) {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
	} else if req.TargetType == project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_TASK {
		issueItem, err := issue_dao.IssueDao.Get(ctx, req.ProjectId, req.TargetId)
		if err != nil {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
		if issueItem.IssueType != int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_TASK) {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
	} else if req.TargetType == project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BUG {
		issueItem, err := issue_dao.IssueDao.Get(ctx, req.ProjectId, req.TargetId)
		if err != nil {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
		if issueItem.IssueType != int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_BUG) {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
	} else if req.TargetType == project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_REQUIRE_MENT {
		exist, err := requirement_dao.RequirementInfoDao.Exist(ctx, req.ProjectId, req.TargetId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_share_api.CreateShareResponse{
				Code:   project_share_api.CreateShareResponse_CODE_NO_TARGET,
				ErrMsg: "分享目标不存在",
			}, nil
		}
	}

	shareId := uuid.NewString()
	shareSecret := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.ShareDao.Insert(sessCtx, &project_dao.ShareInfoDbItem{
			ShareId:     shareId,
			ProjectId:   req.ProjectId,
			TargetType:  uint32(req.TargetType),
			TargetId:    req.TargetId,
			ExpireTime:  req.ExpireTime,
			ShareSecret: shareSecret,
			ShareUserId: sessionItem.UserId,
			ShareTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_share_api.CreateShareResponse{
			Code:        project_share_api.CreateShareResponse_CODE_OK,
			ShareId:     shareId,
			ShareSecret: shareSecret,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*project_share_api.CreateShareResponse), nil
}

func (apiImpl *ProjectShareApiImpl) RemoveShare(ctx context.Context, req *project_share_api.RemoveShareRequest) (*project_share_api.RemoveShareResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_share_api.RemoveShareResponse{
			Code:   project_share_api.RemoveShareResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_share_api.RemoveShareResponse{
			Code:   project_share_api.RemoveShareResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_share_api.RemoveShareResponse{
			Code:   project_share_api.RemoveShareResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_share_api.RemoveShareResponse{
			Code:   project_share_api.RemoveShareResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	shareItem, err := project_dao.ShareDao.Get(ctx, req.ProjectId, req.ShareId)
	if err != nil { //对象不存在
		return &project_share_api.RemoveShareResponse{
			Code: project_share_api.RemoveShareResponse_CODE_OK,
		}, nil
	}
	if !(shareItem.ShareUserId == sessionItem.UserId || projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_share_api.RemoveShareResponse{
			Code:   project_share_api.RemoveShareResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.ShareDao.Remove(sessCtx, req.ProjectId, req.ShareId)
		if err != nil {
			return nil, err
		}
		return &project_share_api.RemoveShareResponse{
			Code: project_share_api.RemoveShareResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_share_api.RemoveShareResponse), nil
}

func (apiImpl *ProjectShareApiImpl) ListShare(ctx context.Context, req *project_share_api.ListShareRequest) (*project_share_api.ListShareResponse, error) {
	emptyList := []*project_share_api.ShareInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_share_api.ListShareResponse{
			Code:          project_share_api.ListShareResponse_CODE_WRONG_SESSION,
			ErrMsg:        "会话不存在",
			ShareInfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_share_api.ListShareResponse{
			Code:          project_share_api.ListShareResponse_CODE_NO_PROJECT,
			ErrMsg:        "项目不存在",
			ShareInfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_share_api.ListShareResponse{
			Code:          project_share_api.ListShareResponse_CODE_NO_PERMISSION,
			ErrMsg:        "没有权限",
			ShareInfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := project_dao.ShareDao.Count(ctx, req.ProjectId, req.FilterByTargetType, uint32(req.TargetType), req.FilterByTargetId, req.TargetId)
	if err != nil {
		return nil, err
	}
	shareItemList, err := project_dao.ShareDao.List(ctx, req.ProjectId, req.FilterByTargetType, uint32(req.TargetType), req.FilterByTargetId, req.TargetId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userIdList := []string{}
	for _, shareItem := range shareItemList {
		userIdList = append(userIdList, shareItem.ShareUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//获取目标标题
	targetNameMap, err := apiImpl.getTargetNameMap(ctx, req.ProjectId, shareItemList)
	if err != nil {
		return nil, err
	}
	//生成结果
	shareInfoList := []*project_share_api.ShareInfo{}
	for _, shareItem := range shareItemList {
		shareInfo := shareItem.ToShareInfo()
		userItem, ok := userItemMap[shareItem.ShareUserId]
		if ok {
			shareInfo.ShareDisplayName = userItem.BasicInfo.DisplayName
			shareInfo.ShareLogoUri = userItem.BasicInfo.LogoUri
		}
		shareInfo.TargetName = targetNameMap[shareItem.TargetId]
		shareInfoList = append(shareInfoList, shareInfo)
	}

	return &project_share_api.ListShareResponse{
		Code:          project_share_api.ListShareResponse_CODE_OK,
		TotalCount:    count,
		ShareInfoList: shareInfoList,
	}, nil
}

func (apiImpl *ProjectShareApiImpl) getTargetNameMap(ctx context.Context, projectId string, shareItemList []*project_dao.ShareInfoDbItem) (map[string]string, error) {
	targetNameMap := map[string]string{}

	issueIdList := []string{}
	reqIdList := []string{}
	entryIdList := []string{}

	for _, shareItem := range shareItemList {
		if shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN) ||
			shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_DOC) ||
			shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BOARD) {
			entryIdList = append(entryIdList, shareItem.TargetId)
		} else if shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_TASK) || shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BUG) {
			issueIdList = append(issueIdList, shareItem.TargetId)
		} else if shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_REQUIRE_MENT) {
			reqIdList = append(reqIdList, shareItem.TargetId)
		}
	}

	if len(issueIdList) > 0 {
		issueItemList, err := issue_dao.IssueDao.ListById(ctx, projectId, issueIdList)
		if err != nil {
			return nil, err
		}
		for _, issueItem := range issueItemList {
			targetNameMap[issueItem.IssueId] = issueItem.BasicInfo.Title
		}
	}

	if len(entryIdList) > 0 {
		entryItemList, err := project_entry_dao.EntryDao.ListById(ctx, entryIdList)
		if err != nil {
			return nil, err
		}
		for _, entryItem := range entryItemList {
			targetNameMap[entryItem.EntryId] = entryItem.EntryTitle
		}
	}

	if len(reqIdList) > 0 {
		reqItemList, err := requirement_dao.RequirementInfoDao.ListById(ctx, projectId, reqIdList)
		if err != nil {
			return nil, err
		}
		for _, reqItem := range reqItemList {
			targetNameMap[reqItem.RequirementId] = reqItem.BaseInfo.Title
		}
	}
	return targetNameMap, nil
}

func (apiImpl *ProjectShareApiImpl) GetShareBySecret(ctx context.Context, req *project_share_api.GetShareBySecretRequest) (*project_share_api.GetShareBySecretResponse, error) {
	emptyInfo := &project_share_api.ShareInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_share_api.GetShareBySecretResponse{
			Code:      project_share_api.GetShareBySecretResponse_CODE_WRONG_SECRET,
			ErrMsg:    "错误的访问密钥",
			ShareInfo: emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_share_api.GetShareBySecretResponse{
			Code:      project_share_api.GetShareBySecretResponse_CODE_TIME_EXPIRED,
			ErrMsg:    "分享已过期",
			ShareInfo: emptyInfo,
		}, nil
	}

	//获取目标名称
	targetNameMap, err := apiImpl.getTargetNameMap(ctx, shareItem.ProjectId, []*project_dao.ShareInfoDbItem{shareItem})
	if err != nil {
		return nil, err
	}

	//获取用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{shareItem.ShareUserId})
	if err != nil {
		return nil, err
	}

	//生成结果
	shareInfo := shareItem.ToShareInfo()
	shareInfo.TargetName = targetNameMap[shareItem.TargetId]
	if len(userItemList) > 0 {
		shareInfo.ShareDisplayName = userItemList[0].BasicInfo.DisplayName
		shareInfo.ShareLogoUri = userItemList[0].BasicInfo.LogoUri
	}

	return &project_share_api.GetShareBySecretResponse{
		Code:      project_share_api.GetShareBySecretResponse_CODE_OK,
		ShareInfo: shareInfo,
	}, nil
}
