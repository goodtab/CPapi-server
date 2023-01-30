package admin_project_member_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_member_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

type ProjectMemberAdminApiImpl struct {
	project_member_api.UnimplementedProjectMemberAdminApiServer
	adminCfgPath string
}

func NewProjectMemberAdminApiImpl(adminCfgPath string) *ProjectMemberAdminApiImpl {
	return &ProjectMemberAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *ProjectMemberAdminApiImpl) ListRole(ctx context.Context, req *project_member_api.AdminListRoleRequest) (*project_member_api.AdminListRoleResponse, error) {
	emptyList := []*project_member_api.RoleInfo{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_member_api.AdminListRoleResponse{
			Code:         project_member_api.AdminListRoleResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			RoleInfoList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_member_api.AdminListRoleResponse{
			Code:         project_member_api.AdminListRoleResponse_CODE_NOT_AUTH,
			ErrMsg:       "未授权会话",
			RoleInfoList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.ProjectMember.Read {
		return &project_member_api.AdminListRoleResponse{
			Code:         project_member_api.AdminListRoleResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			RoleInfoList: emptyList,
		}, nil
	}

	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.AdminListRoleResponse{
			Code:         project_member_api.AdminListRoleResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			RoleInfoList: emptyList,
		}, nil
	}

	roleItemList, err := project_dao.MemberRoleDao.ListByProjectId(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}

	infoList := []*project_member_api.RoleInfo{}
	for _, roleItem := range roleItemList {
		infoList = append(infoList, roleItem.ToRoleInfo())
	}

	return &project_member_api.AdminListRoleResponse{
		Code:         project_member_api.AdminListRoleResponse_CODE_OK,
		RoleInfoList: infoList,
	}, nil
}

func (apiImpl *ProjectMemberAdminApiImpl) List(ctx context.Context, req *project_member_api.AdminListRequest) (*project_member_api.AdminListResponse, error) {
	emptyList := []*project_member_api.MemberInfo{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_member_api.AdminListResponse{
			Code:           project_member_api.AdminListResponse_CODE_WRONG_SESSION,
			ErrMsg:         "会话不存在",
			MemberInfoList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_member_api.AdminListResponse{
			Code:           project_member_api.AdminListResponse_CODE_NOT_AUTH,
			ErrMsg:         "未授权会话",
			MemberInfoList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.ProjectMember.Read {
		return &project_member_api.AdminListResponse{
			Code:           project_member_api.AdminListResponse_CODE_NO_PERMISSION,
			ErrMsg:         "没有权限",
			MemberInfoList: emptyList,
		}, nil
	}

	//读取项目信息
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_member_api.AdminListResponse{
			Code:           project_member_api.AdminListResponse_CODE_NO_PROJECT,
			ErrMsg:         "项目不存在",
			MemberInfoList: emptyList,
		}, nil
	}
	//读取角色信息
	roleItemList, err := project_dao.MemberRoleDao.ListByProjectId(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	roleItemMap := map[string]*project_dao.RoleInfoDbItem{}
	for _, roleItem := range roleItemList {
		roleItemMap[roleItem.RoleId] = roleItem
	}
	//列出成员
	memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	//补充目标信息
	goalIdList := []string{}
	for _, memberItem := range memberItemList {
		if memberItem.LastGoalId != "" {
			goalIdList = append(goalIdList, memberItem.LastGoalId)
		}
	}
	goalItemList, err := project_dao.GoalInfoDao.ListById(ctx, req.ProjectId, goalIdList)
	if err != nil {
		return nil, err
	}
	goalItemMap := map[string]*project_dao.GoalInfoDbItem{}
	for _, goalItem := range goalItemList {
		goalItemMap[goalItem.GoalId] = goalItem
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, memberItem := range memberItemList {
		memberUserIdList = append(memberUserIdList, memberItem.MemberUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, memberUserIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//组装结果
	infoList := []*project_member_api.MemberInfo{}
	for _, memberItem := range memberItemList {
		logoUri := ""
		displayName := ""
		userItem, ok := userItemMap[memberItem.MemberUserId]
		if ok {
			logoUri = userItem.BasicInfo.LogoUri
			displayName = userItem.BasicInfo.DisplayName
		}
		info := memberItem.ToMemberInfo(logoUri, displayName)
		roleItem, ok := roleItemMap[memberItem.RoleId]
		if ok {
			info.RoleName = roleItem.BasicInfo.RoleName
			info.CanAdmin = roleItem.BasicInfo.Admin
		}
		if info.MemberUserId == projectItem.OwnerUserId {
			info.IsProjectOwner = true
			info.CanAdmin = true
		}
		goalItem, ok := goalItemMap[memberItem.MemberUserId]
		if ok {
			info.LastGoalInfo = goalItem.BasicInfo.ToBasicGoalInfo()
		}
		online, _ := dao.CacheDao.ExistUser(ctx, memberItem.MemberUserId)
		info.Online = online
		infoList = append(infoList, info)
	}

	return &project_member_api.AdminListResponse{
		Code:           project_member_api.AdminListResponse_CODE_OK,
		MemberInfoList: infoList,
	}, nil
}

func (apiImpl *ProjectMemberAdminApiImpl) Add(ctx context.Context, req *project_member_api.AdminAddRequest) (*project_member_api.AdminAddResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.ProjectMember.Add {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	if req.RoleId == "" {
		req.RoleId = projectItem.DefaultRoleId
	}
	exist, err := project_dao.MemberRoleDao.Exist(ctx, req.ProjectId, req.RoleId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_NO_ROLE,
			ErrMsg: "项目角色不存在",
		}, nil
	}
	exist, err = project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.UserId, true, false)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_ALLREADY_IN_PROJECT,
			ErrMsg: "项目成员已经存在",
		}, nil
	}
	exist, err = user_dao.UserInfoDao.ExistById(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.AdminAddResponse{
			Code:   project_member_api.AdminAddResponse_CODE_NO_USER,
			ErrMsg: "用户不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_common.AddMember(sessCtx, nowTime, projectItem, req.UserId, "")
		if err != nil {
			return nil, err
		}
		if req.RoleId != projectItem.DefaultRoleId {
			err = project_dao.MemberInfoDao.UpdateRole(sessCtx, req.ProjectId, req.UserId, req.RoleId)
			if err != nil {
				return nil, err
			}
		}
		return &project_member_api.AdminAddResponse{
			Code: project_member_api.AdminAddResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_member_api.AdminAddResponse), nil
}

func (apiImpl *ProjectMemberAdminApiImpl) Remove(ctx context.Context, req *project_member_api.AdminRemoveRequest) (*project_member_api.AdminRemoveResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_member_api.AdminRemoveResponse{
			Code:   project_member_api.AdminRemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_member_api.AdminRemoveResponse{
			Code:   project_member_api.AdminRemoveResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.ProjectMember.Remove {
		return &project_member_api.AdminRemoveResponse{
			Code:   project_member_api.AdminRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_member_api.AdminRemoveResponse{
			Code:   project_member_api.AdminRemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.UserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.AdminRemoveResponse{
			Code:   project_member_api.AdminRemoveResponse_CODE_NO_MEMBER,
			ErrMsg: "项目成员不存在",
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
		return &project_member_api.AdminRemoveResponse{
			Code: project_member_api.AdminRemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_member_api.AdminRemoveResponse), nil
}
