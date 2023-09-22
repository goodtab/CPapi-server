package appstore_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/appstore_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_app_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_app_dao"
)

func (apiImpl *AppstoreApiImpl) ListApp(ctx context.Context, req *appstore_api.ListAppRequest) (*appstore_api.ListAppResponse, error) {
	userId := ""
	if req.SessionId != "" {
		sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
		if ok {
			userId = sessionItem.UserId
		}
	}

	count, err := appstore_dao.AppDao.Count(ctx, req.ListParam)
	if err != nil {
		return nil, err
	}
	appItemList, err := appstore_dao.AppDao.List(ctx, req.ListParam, int64(req.Offset), int64(req.Limit), req.SortKey)
	if err != nil {
		return nil, err
	}
	//补充分类信息
	cateIdList := []string{}
	appIdList := []string{}
	for _, appItem := range appItemList {
		appIdList = append(appIdList, appItem.AppId)
		if appItem.MajorCateId != "" {
			cateIdList = append(cateIdList, appItem.MajorCateId)
		}
		if appItem.MinorCateId != "" {
			cateIdList = append(cateIdList, appItem.MinorCateId)
		}
		if appItem.SubMinorCateId != "" {
			cateIdList = append(cateIdList, appItem.SubMinorCateId)
		}
	}
	cateItemList, err := appstore_dao.CateDao.ListById(ctx, cateIdList)
	if err != nil {
		return nil, err
	}
	cateNameMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}
	//获取已点赞应用
	agreeMap := map[string]bool{}
	if userId != "" {
		agreeAppIdList, err := appstore_dao.AgreeDao.DistinctAppId(ctx, appIdList, userId)
		if err != nil {
			return nil, err
		}
		for _, agreeAppId := range agreeAppIdList {
			agreeMap[agreeAppId] = true
		}
	}

	//生成结果
	appInfoList := []*appstore_api.AppInfo{}
	for _, appItem := range appItemList {
		appInfo := appItem.ToAppInfo()
		appInfo.MajorCate.CateName = cateNameMap[appInfo.MajorCate.CateId]
		appInfo.MinorCate.CateName = cateNameMap[appInfo.MinorCate.CateId]
		appInfo.SubMinorCate.CateName = cateNameMap[appInfo.SubMinorCate.CateId]
		appInfo.MyAgree = agreeMap[appItem.AppId]
		appInfoList = append(appInfoList, appInfo)
	}

	return &appstore_api.ListAppResponse{
		Code:        appstore_api.ListAppResponse_CODE_OK,
		TotalCount:  count,
		AppInfoList: appInfoList,
	}, nil
}

func (apiImpl *AppstoreApiImpl) GetApp(ctx context.Context, req *appstore_api.GetAppRequest) (*appstore_api.GetAppResponse, error) {
	userId := ""
	if req.SessionId != "" {
		sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
		if ok {
			userId = sessionItem.UserId
		}
	}

	emptyAppInfo := &appstore_api.AppInfo{
		BaseInfo:     &appstore_api.BaseAppInfo{},
		MajorCate:    &appstore_api.MajorCate{},
		MinorCate:    &appstore_api.MinorCate{},
		SubMinorCate: &appstore_api.SubMinorCate{},
		AppPerm: &appstore_api.AppPerm{
			NetPerm:    &appstore_api.AppNetPerm{},
			MemberPerm: &appstore_api.AppMemberPerm{},
			IssuePerm:  &appstore_api.AppIssuePerm{},
			EventPerm:  &appstore_api.AppEventPerm{},
			FsPerm:     &appstore_api.AppFsPerm{},
		},
	}
	appItem, err := appstore_dao.AppDao.Get(ctx, req.AppId)
	if err != nil {
		return &appstore_api.GetAppResponse{
			Code:    appstore_api.GetAppResponse_CODE_NO_APP,
			ErrMsg:  "应用不存在",
			AppInfo: emptyAppInfo,
		}, nil
	}
	//补充分类信息
	cateIdList := []string{}
	if appItem.MajorCateId != "" {
		cateIdList = append(cateIdList, appItem.MajorCateId)
	}
	if appItem.MinorCateId != "" {
		cateIdList = append(cateIdList, appItem.MinorCateId)
	}
	if appItem.SubMinorCateId != "" {
		cateIdList = append(cateIdList, appItem.SubMinorCateId)
	}
	cateItemList, err := appstore_dao.CateDao.ListById(ctx, cateIdList)
	if err != nil {
		return nil, err
	}
	cateNameMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}
	//获取已点赞应用
	agreeAppIdList := []string{}
	if userId != "" {
		agreeAppIdList, err = appstore_dao.AgreeDao.DistinctAppId(ctx, []string{appItem.AppId}, userId)
		if err != nil {
			return nil, err
		}
	}
	//生成结果
	appInfo := appItem.ToAppInfo()
	appInfo.MajorCate.CateName = cateNameMap[appInfo.MajorCate.CateId]
	appInfo.MinorCate.CateName = cateNameMap[appInfo.MinorCate.CateId]
	appInfo.SubMinorCate.CateName = cateNameMap[appInfo.SubMinorCate.CateId]
	appInfo.MyAgree = len(agreeAppIdList) > 0
	return &appstore_api.GetAppResponse{
		Code:    appstore_api.GetAppResponse_CODE_OK,
		AppInfo: appInfo,
	}, nil
}

func (apiImpl *AppstoreApiImpl) GetInstallInfo(ctx context.Context, req *appstore_api.GetInstallInfoRequest) (*appstore_api.GetInstallInfoResponse, error) {
	emptyInfo := &appstore_api.InstallInfo{
		ProjectList: []*appstore_api.ProjectInstallInfo{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &appstore_api.GetInstallInfoResponse{
			Code:        appstore_api.GetInstallInfoResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			InstallInfo: emptyInfo,
		}, nil
	}

	exist, err := appstore_dao.AppDao.Exist(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &appstore_api.GetInstallInfoResponse{
			Code:        appstore_api.GetInstallInfoResponse_CODE_NO_APP,
			ErrMsg:      "应用不存在",
			InstallInfo: emptyInfo,
		}, nil
	}

	userAppExist, err := user_app_dao.AppDao.ExistAppIdInStore(ctx, sessionItem.UserId, req.AppId)
	if err != nil {
		return nil, err
	}
	projectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	projectInfoList, err := project_dao.ProjectInfoDao.ListById(ctx, projectIdList, true, false)
	if err != nil {
		return nil, err
	}

	roleInfoList, err := project_dao.MemberRoleDao.ListByProjectIdList(ctx, projectIdList)
	if err != nil {
		return nil, err
	}
	roleInfoMap := map[string]*project_dao.RoleInfoDbItem{}
	for _, roleInfo := range roleInfoList {
		roleInfoMap[roleInfo.RoleId] = roleInfo
	}
	memberInfoList, err := project_dao.MemberInfoDao.ListMemberByProjectAndUser(ctx, projectIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]*project_dao.MemberInfoDbItem{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.ProjectId] = memberInfo
	}

	prjInstallList, err := project_app_dao.AppDao.ListInstallProject(ctx, projectIdList, req.AppId)
	if err != nil {
		return nil, err
	}
	prjInstallMap := map[string]bool{}
	for _, prjId := range prjInstallList {
		prjInstallMap[prjId] = true
	}

	projectInstallList := []*appstore_api.ProjectInstallInfo{}
	for _, projectInfo := range projectInfoList {
		canInstall := false
		if !projectInfo.Setting.DisableAppStore {
			if projectInfo.OwnerUserId == sessionItem.UserId {
				canInstall = true
			} else {
				memberInfo, ok := memberInfoMap[projectInfo.ProjectId]
				if ok {
					roleInfo, ok := roleInfoMap[memberInfo.RoleId]
					if ok && roleInfo.BasicInfo.Admin {
						canInstall = true
					}
				}
			}
		}
		projectInstallList = append(projectInstallList, &appstore_api.ProjectInstallInfo{
			ProjectId:   projectInfo.ProjectId,
			ProjectName: projectInfo.BasicInfo.ProjectName,
			HasInstall:  prjInstallMap[projectInfo.ProjectId],
			CanInstall:  canInstall,
		})
	}

	return &appstore_api.GetInstallInfoResponse{
		Code: appstore_api.GetInstallInfoResponse_CODE_OK,
		InstallInfo: &appstore_api.InstallInfo{
			UserInstall: userAppExist,
			ProjectList: projectInstallList,
		},
	}, nil
}
