package admin_project_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/user_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

type ProjectAdminApiImpl struct {
	project_api.UnimplementedProjectAdminApiServer
	adminCfgPath string
	restrictCfg  *config.RestrictCfg
}

func NewProjectAdminApiImpl(adminCfgPath string, restrictCfg *config.RestrictCfg) *ProjectAdminApiImpl {
	return &ProjectAdminApiImpl{adminCfgPath: adminCfgPath, restrictCfg: restrictCfg}
}

func (apiImpl *ProjectAdminApiImpl) List(ctx context.Context, req *project_api.AdminListRequest) (*project_api.AdminListResponse, error) {
	emptyList := []*project_api.ProjectInfo{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_api.AdminListResponse{
			Code:            project_api.AdminListResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			ProjectInfoList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_api.AdminListResponse{
			Code:            project_api.AdminListResponse_CODE_NOT_AUTH,
			ErrMsg:          "未授权会话",
			ProjectInfoList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Project.Read {
		return &project_api.AdminListResponse{
			Code:            project_api.AdminListResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			ProjectInfoList: emptyList,
		}, nil
	}

	projectIdList := []string{}
	if req.FilterByUserId {
		projectIdList, err = project_dao.MemberInfoDao.ListProjectByMember(ctx, req.UserId)
		if err != nil {
			return nil, err
		}
	}
	listParam := &project_dao.ListProjectByAdminApiParam{
		FilterClosed:      req.FilterClosed,
		Closed:            req.Closed,
		FilterByKeyword:   req.FilterByKeyword,
		Keyword:           req.Keyword,
		FilterByRemove:    req.FilterByRemove,
		Remove:            req.Remove,
		FilterByProjectId: req.FilterByUserId,
		ProjectIdList:     projectIdList,
	}
	count, err := project_dao.ProjectInfoDao.CountByAdminApi(ctx, listParam)
	if err != nil {
		return nil, err
	}
	projectItemList, err := project_dao.ProjectInfoDao.ListByAdminApi(ctx, listParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, projectItem := range projectItemList {
		memberUserIdList = append(memberUserIdList, projectItem.OwnerUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoByUserId(ctx, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	infoList := []*project_api.ProjectInfo{}
	for _, projectItem := range projectItemList {
		info := projectItem.ToProjectInfo(&project_api.UserProjectPerm{
			CanUpdate: true,
		})
		memberInfo, ok := memberInfoMap[info.OwnerUserId]
		if ok {
			info.OwnerDisplayName = memberInfo.DisplayName
			info.OwnerLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_api.AdminListResponse{
		Code:            project_api.AdminListResponse_CODE_OK,
		TotalCount:      count,
		ProjectInfoList: infoList,
	}, nil
}

func (apiImpl *ProjectAdminApiImpl) Get(ctx context.Context, req *project_api.AdminGetRequest) (*project_api.AdminGetResponse, error) {
	emptyInfo := &project_api.ProjectInfo{
		BasicInfo:       &project_api.BasicProjectInfo{},
		UserProjectPerm: &project_api.UserProjectPerm{},
	}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_api.AdminGetResponse{
			Code:        project_api.AdminGetResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			ProjectInfo: emptyInfo,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_api.AdminGetResponse{
			Code:        project_api.AdminGetResponse_CODE_NOT_AUTH,
			ErrMsg:      "未授权会话",
			ProjectInfo: emptyInfo,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Project.Read {
		return &project_api.AdminGetResponse{
			Code:        project_api.AdminGetResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			ProjectInfo: emptyInfo,
		}, nil
	}

	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_api.AdminGetResponse{
			Code:        project_api.AdminGetResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			ProjectInfo: emptyInfo,
		}, nil
	}
	memberInfoList, err := api_common.ListMemberInfoByUserId(ctx, []string{projectItem.OwnerUserId})
	if err != nil {
		return nil, err
	}
	info := projectItem.ToProjectInfo(&project_api.UserProjectPerm{
		CanUpdate: true,
	})
	if len(memberInfoList) > 0 {
		info.OwnerDisplayName = memberInfoList[0].DisplayName
		info.OwnerLogoUri = memberInfoList[0].LogoUri
	}
	return &project_api.AdminGetResponse{
		Code:        project_api.AdminGetResponse_CODE_OK,
		ProjectInfo: info,
	}, nil
}

func (apiImpl *ProjectAdminApiImpl) Create(ctx context.Context, req *project_api.AdminCreateRequest) (*project_api.AdminCreateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_api.AdminCreateResponse{
			Code:   project_api.AdminCreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_api.AdminCreateResponse{
			Code:   project_api.AdminCreateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Project.Create {
		return &project_api.AdminCreateResponse{
			Code:   project_api.AdminCreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, req.OwnerUserId)
	if err != nil {
		return &project_api.AdminCreateResponse{
			Code:   project_api.AdminCreateResponse_CODE_NO_OWNER_USER,
			ErrMsg: "对应用户不存在",
		}, nil
	}
	if userItem.UserState != uint32(user_api.USER_STATE_USER_STATE_NORMAL) {
		return &project_api.AdminCreateResponse{
			Code:   project_api.AdminCreateResponse_CODE_NO_OWNER_USER,
			ErrMsg: "对应用户不是可用状态",
		}, nil
	}

	projectId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_common.AddProject(sessCtx, projectId, req.BasicInfo.ProjectName, req.BasicInfo.ProjectDesc, req.OwnerUserId, nowTime, apiImpl.restrictCfg)
		if err != nil {
			return nil, err
		}
		return &project_api.AdminCreateResponse{
			Code:      project_api.AdminCreateResponse_CODE_OK,
			ProjectId: projectId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_api.AdminCreateResponse), nil
}

func (apiImpl *ProjectAdminApiImpl) Update(ctx context.Context, req *project_api.AdminUpdateRequest) (*project_api.AdminUpdateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_api.AdminUpdateResponse{
			Code:   project_api.AdminUpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_api.AdminUpdateResponse{
			Code:   project_api.AdminUpdateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Project.Update {
		return &project_api.AdminUpdateResponse{
			Code:   project_api.AdminUpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, req.OwnerUserId)
	if err != nil {
		return &project_api.AdminUpdateResponse{
			Code:   project_api.AdminUpdateResponse_CODE_NO_OWNER_USER,
			ErrMsg: "对应用户不存在",
		}, nil
	}
	if userItem.UserState != uint32(user_api.USER_STATE_USER_STATE_NORMAL) {
		return &project_api.AdminUpdateResponse{
			Code:   project_api.AdminUpdateResponse_CODE_NO_OWNER_USER,
			ErrMsg: "对应用户不是可用状态",
		}, nil
	}

	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_api.AdminUpdateResponse{
			Code:   project_api.AdminUpdateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		if projectItem.OwnerUserId != req.OwnerUserId {
			err = api_common.AddMember(sessCtx, nowTime, projectItem, req.OwnerUserId, "")
			if err != nil {
				return nil, err
			}
		}
		err = project_dao.ProjectInfoDao.UpdateBasicInfo(sessCtx, req.ProjectId, &project_dao.BasicProjectInfoDbItem{
			ProjectName: req.BasicInfo.ProjectName,
			ProjectDesc: req.BasicInfo.ProjectDesc,
		})
		if err != nil {
			return nil, err
		}
		if projectItem.OwnerUserId != req.OwnerUserId {
			err = project_dao.ProjectInfoDao.SetOwner(sessCtx, req.ProjectId, req.OwnerUserId, nowTime)
			if err != nil {
				return nil, err
			}
		}
		return &project_api.AdminUpdateResponse{
			Code: project_api.AdminUpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_api.AdminUpdateResponse), nil
}
