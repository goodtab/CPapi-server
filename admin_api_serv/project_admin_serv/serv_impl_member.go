package project_admin_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/server/admin-proto-gen-go/project_admin"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectAdminApiImpl) ListMember(ctx context.Context, req *project_admin.ListMemberRequest) (*project_admin.ListMemberResponse, error) {
	emptyList := []*project_admin.MemberInfo{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.ListMemberResponse{
			Code:     project_admin.ListMemberResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			InfoList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.ListMemberResponse{
			Code:     project_admin.ListMemberResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			InfoList: emptyList,
		}, nil
	}
	//检查项目是否存在
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_admin.ListMemberResponse{
			Code:     project_admin.ListMemberResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	}
	memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userIdList := []string{}
	for _, memberItem := range memberItemList {
		userIdList = append(userIdList, memberItem.MemberUserId)
	}
	extraUserMap := map[string]*user_dao.UserInfoDbItem{}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	for _, userItem := range userItemList {
		extraUserMap[userItem.UserId] = userItem
	}
	infoList := []*project_admin.MemberInfo{}
	for _, memberItem := range memberItemList {
		displayName := ""
		logoUri := ""
		extraUser, ok := extraUserMap[memberItem.MemberUserId]
		if ok {
			displayName = extraUser.BasicInfo.DisplayName
			logoUri = extraUser.BasicInfo.LogoUri
		}
		info := memberItem.ToMemberAdminInfo(logoUri, displayName)
		info.Online, _ = dao.CacheDao.ExistUser(ctx, memberItem.MemberUserId)
		if memberItem.MemberUserId == projectItem.OwnerUserId {
			info.IsProjectOwner = true
		}
		infoList = append(infoList, info)
	}
	return &project_admin.ListMemberResponse{
		Code:     project_admin.ListMemberResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectAdminApiImpl) AddMember(ctx context.Context, req *project_admin.AddMemberRequest) (*project_admin.AddMemberResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.AddMemberResponse{
			Code:   project_admin.AddMemberResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.AddMemberResponse{
			Code:   project_admin.AddMemberResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}
	//检查项目是否存在
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_admin.AddMemberResponse{
			Code:   project_admin.AddMemberResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	if projectItem.Closed {
		return &project_admin.AddMemberResponse{
			Code:   project_admin.AddMemberResponse_CODE_NO_PROJECT, //FIXME
			ErrMsg: "项目已关闭",
		}, nil
	}
	//检查用户是否存在
	exist, err := user_dao.UserInfoDao.ExistById(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_admin.AddMemberResponse{
			Code:   project_admin.AddMemberResponse_CODE_NO_USER,
			ErrMsg: "用户不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		nowTime := time.Now().UnixNano() / 1e6
		err := api_common.AddMember(sessCtx, nowTime, projectItem, req.UserId, "")
		if err != nil {
			return nil, err
		}
		return &project_admin.AddMemberResponse{
			Code: project_admin.AddMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.AddMemberNotice{
		ProjectId:    req.ProjectId,
		MemberUserId: req.UserId,
	})
	return ret.(*project_admin.AddMemberResponse), nil
}

func (apiImpl *ProjectAdminApiImpl) RemoveMember(ctx context.Context, req *project_admin.RemoveMemberRequest) (*project_admin.RemoveMemberResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.RemoveMemberResponse{
			Code:   project_admin.RemoveMemberResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.RemoveMemberResponse{
			Code:   project_admin.RemoveMemberResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}
	//检查项目是否存在
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_admin.RemoveMemberResponse{
			Code:   project_admin.RemoveMemberResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	if projectItem.Closed {
		return &project_admin.RemoveMemberResponse{
			Code:   project_admin.RemoveMemberResponse_CODE_NO_PROJECT, //FIXME
			ErrMsg: "项目已关闭",
		}, nil
	}
	//检查是否是成员
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.UserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_admin.RemoveMemberResponse{
			Code:   project_admin.RemoveMemberResponse_CODE_USER_NOT_IN_PROJECT,
			ErrMsg: "项目成员不存在",
		}, nil
	}

	//项目owner不能删除
	if projectItem.OwnerUserId == req.UserId {
		return &project_admin.RemoveMemberResponse{
			Code:   project_admin.RemoveMemberResponse_CODE_USER_IS_OWNER,
			ErrMsg: "不能删除超级管理员",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_common.RemoveMember(sessCtx, req.ProjectId, req.UserId, projectItem.DefaultRoleId)
		if err != nil {
			return nil, err
		}
		return &project_admin.RemoveMemberResponse{
			Code: project_admin.RemoveMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.RemoveMemberNotice{
		ProjectId:    req.ProjectId,
		MemberUserId: req.UserId,
	})
	return ret.(*project_admin.RemoveMemberResponse), nil
}
