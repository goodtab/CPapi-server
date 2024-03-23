package org_member_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/org_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/org_member_api"
)

func (apiImpl *OrgMemberApiImpl) GetProjectStatus(ctx context.Context, req *org_member_api.GetProjectStatusRequest) (*org_member_api.GetProjectStatusResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &org_member_api.GetProjectStatusResponse{
			Code:                 org_member_api.GetProjectStatusResponse_CODE_WRONG_SESSION,
			ErrMsg:               "会话不存在",
			CurProjectIdList:     emptyList,
			CanJoinProjectIdList: emptyList,
		}, nil
	}
	exist, err := org_dao.OrgInfoDao.Exist(ctx, req.OrgId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_member_api.GetProjectStatusResponse{
			Code:                 org_member_api.GetProjectStatusResponse_CODE_NO_ORG,
			ErrMsg:               "组织不存在",
			CurProjectIdList:     emptyList,
			CanJoinProjectIdList: emptyList,
		}, nil
	}
	exist, err = org_dao.MemberDao.Exist(ctx, req.OrgId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_member_api.GetProjectStatusResponse{
			Code:                 org_member_api.GetProjectStatusResponse_CODE_NO_PERMISSION,
			ErrMsg:               "没有权限",
			CurProjectIdList:     emptyList,
			CanJoinProjectIdList: emptyList,
		}, nil
	}
	exist, err = org_dao.MemberDao.Exist(ctx, req.OrgId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_member_api.GetProjectStatusResponse{
			Code:                 org_member_api.GetProjectStatusResponse_CODE_NO_MEMBER,
			ErrMsg:               "团队成员不存在",
			CurProjectIdList:     emptyList,
			CanJoinProjectIdList: emptyList,
		}, nil
	}

	//列出我的项目
	myProjectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	myProjectIdMap := map[string]bool{}
	for _, prjId := range myProjectIdList {
		myProjectIdMap[prjId] = true
	}
	//列出目标用户项目
	userProjectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(ctx, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	//计算相同的项目
	curProjectIdList := []string{}
	newProjectIdList := []string{}
	for _, prjId := range userProjectIdList {
		if myProjectIdMap[prjId] {
			curProjectIdList = append(curProjectIdList, prjId)
		} else {
			newProjectIdList = append(newProjectIdList, prjId)
		}
	}
	//检查当前用户在newProjectIdList中的角色
	roleItemList, err := project_dao.MemberRoleDao.ListByProjectIdList(ctx, newProjectIdList)
	if err != nil {
		return nil, err
	}
	adminRoleMap := map[string]bool{}
	for _, roleItem := range roleItemList {
		if roleItem.BasicInfo.Admin {
			adminRoleMap[roleItem.RoleId] = true
		}
	}
	memberItemList, err := project_dao.MemberInfoDao.ListMemberByProjectAndUser(ctx, newProjectIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	projectItemList, err := project_dao.ProjectInfoDao.ListById(ctx, newProjectIdList, true, false)
	if err != nil {
		return nil, err
	}
	projectItemMap := map[string]*project_dao.ProjectInfoDbItem{}
	for _, projectItem := range projectItemList {
		projectItemMap[projectItem.ProjectId] = projectItem
	}

	canJoinProjectIdList := []string{}
	for _, memberItem := range memberItemList {
		projectItem, ok := projectItemMap[memberItem.ProjectId]
		if !ok {
			continue
		}
		if projectItem.OwnerUserId == sessionItem.UserId {
			canJoinProjectIdList = append(canJoinProjectIdList, memberItem.ProjectId)
			continue
		}
		if adminRoleMap[memberItem.ProjectId] {
			canJoinProjectIdList = append(canJoinProjectIdList, memberItem.ProjectId)
		}
	}

	return &org_member_api.GetProjectStatusResponse{
		Code:                 org_member_api.GetProjectStatusResponse_CODE_OK,
		CurProjectIdList:     curProjectIdList,
		CanJoinProjectIdList: canJoinProjectIdList,
	}, nil
}
