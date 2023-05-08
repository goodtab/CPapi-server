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

type AppstoreApiImpl struct {
	appstore_api.UnimplementedAppstoreApiServer
}

func (apiImpl *AppstoreApiImpl) ListMajorCate(ctx context.Context, req *appstore_api.ListMajorCateRequest) (*appstore_api.ListMajorCateResponse, error) {
	cateItemList, err := appstore_dao.CateDao.List(ctx, "", appstore_dao.CATE_LEVEL_MAJOR)
	if err != nil {
		return nil, err
	}

	cateInfoList := []*appstore_api.MajorCate{}
	for _, cateItem := range cateItemList {
		cateInfoList = append(cateInfoList, &appstore_api.MajorCate{
			CateId:         cateItem.CateId,
			CateName:       cateItem.CateName,
			MinorCateCount: cateItem.ChildCount,
		})
	}

	return &appstore_api.ListMajorCateResponse{
		Code:         appstore_api.ListMajorCateResponse_CODE_OK,
		CateInfoList: cateInfoList,
	}, nil
}

func (apiImpl *AppstoreApiImpl) ListMinorCate(ctx context.Context, req *appstore_api.ListMinorCateRequest) (*appstore_api.ListMinorCateResponse, error) {
	emptyList := []*appstore_api.MinorCate{}

	exist, err := appstore_dao.CateDao.Exist(ctx, req.MajorCateId, appstore_dao.CATE_LEVEL_MAJOR)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &appstore_api.ListMinorCateResponse{
			Code:         appstore_api.ListMinorCateResponse_CODE_NO_MAJOR_CATE,
			ErrMsg:       "一级分类不存在",
			CateInfoList: emptyList,
		}, nil
	}
	cateItemList, err := appstore_dao.CateDao.List(ctx, req.MajorCateId, appstore_dao.CATE_LEVEL_MINOR)
	if err != nil {
		return nil, err
	}
	cateInfoList := []*appstore_api.MinorCate{}
	for _, cateItem := range cateItemList {
		cateInfoList = append(cateInfoList, &appstore_api.MinorCate{
			CateId:            cateItem.CateId,
			CateName:          cateItem.CateName,
			SubMinorCateCount: cateItem.ChildCount,
		})
	}
	return &appstore_api.ListMinorCateResponse{
		Code:         appstore_api.ListMinorCateResponse_CODE_OK,
		CateInfoList: cateInfoList,
	}, nil
}

func (apiImpl *AppstoreApiImpl) ListSubMinorCate(ctx context.Context, req *appstore_api.ListSubMinorCateRequest) (*appstore_api.ListSubMinorCateResponse, error) {
	emptyList := []*appstore_api.SubMinorCate{}

	exist, err := appstore_dao.CateDao.Exist(ctx, req.MinorCateId, appstore_dao.CATE_LEVEL_MINOR)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &appstore_api.ListSubMinorCateResponse{
			Code:         appstore_api.ListSubMinorCateResponse_CODE_NO_MINOR_CATE,
			ErrMsg:       "二级分类不存在",
			CateInfoList: emptyList,
		}, nil
	}
	cateItemList, err := appstore_dao.CateDao.List(ctx, req.MinorCateId, appstore_dao.CATE_LEVEL_SUB_MINOR)
	if err != nil {
		return nil, err
	}
	cateInfoList := []*appstore_api.SubMinorCate{}
	for _, cateItem := range cateItemList {
		cateInfoList = append(cateInfoList, &appstore_api.SubMinorCate{
			CateId:   cateItem.CateId,
			CateName: cateItem.CateName,
		})
	}
	return &appstore_api.ListSubMinorCateResponse{
		Code:         appstore_api.ListSubMinorCateResponse_CODE_OK,
		CateInfoList: cateInfoList,
	}, nil
}

func (apiImpl *AppstoreApiImpl) GetCatePath(ctx context.Context, req *appstore_api.GetCatePathRequest) (*appstore_api.GetCatePathResponse, error) {
	emptyInfo := &appstore_api.CatePath{}

	cateIdList := []string{}
	cateId := req.CateId
	for i := 0; i < 3; i++ { //防止死循环
		if cateId == "" {
			break
		}
		tmpCateIdList := []string{cateId}
		tmpCateIdList = append(tmpCateIdList, cateIdList...)
		cateIdList = tmpCateIdList
		cateItem, err := appstore_dao.CateDao.GetWithoutLevel(ctx, cateId)
		if err != nil {
			return &appstore_api.GetCatePathResponse{
				Code:     appstore_api.GetCatePathResponse_CODE_NO_CATE,
				ErrMsg:   "分类不存在",
				CatePath: emptyInfo,
			}, nil
		}
		cateId = cateItem.ParentCateId
	}
	pathInfo := &appstore_api.CatePath{}
	for index, cateId := range cateIdList {
		if index == 0 {
			pathInfo.MajorCateId = cateId
		} else if index == 1 {
			pathInfo.MinorCateId = cateId
		} else if index == 2 {
			pathInfo.SubMinorCateId = cateId
		}
	}
	return &appstore_api.GetCatePathResponse{
		Code:     appstore_api.GetCatePathResponse_CODE_OK,
		CatePath: pathInfo,
	}, nil
}

func (apiImpl *AppstoreApiImpl) ListApp(ctx context.Context, req *appstore_api.ListAppRequest) (*appstore_api.ListAppResponse, error) {
	count, err := appstore_dao.AppDao.Count(ctx, req.ListParam)
	if err != nil {
		return nil, err
	}
	appItemList, err := appstore_dao.AppDao.List(ctx, req.ListParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充分类信息
	cateIdList := []string{}
	for _, appItem := range appItemList {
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
	//生成结果
	appInfoList := []*appstore_api.AppInfo{}
	for _, appItem := range appItemList {
		appInfo := appItem.ToAppInfo()
		appInfo.MajorCate.CateName = cateNameMap[appInfo.MajorCate.CateId]
		appInfo.MinorCate.CateName = cateNameMap[appInfo.MinorCate.CateId]
		appInfo.SubMinorCate.CateName = cateNameMap[appInfo.SubMinorCate.CateId]
		appInfoList = append(appInfoList, appInfo)
	}

	return &appstore_api.ListAppResponse{
		Code:        appstore_api.ListAppResponse_CODE_OK,
		TotalCount:  count,
		AppInfoList: appInfoList,
	}, nil
}

func (apiImpl *AppstoreApiImpl) GetApp(ctx context.Context, req *appstore_api.GetAppRequest) (*appstore_api.GetAppResponse, error) {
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
	//生成结果
	appInfo := appItem.ToAppInfo()
	appInfo.MajorCate.CateName = cateNameMap[appInfo.MajorCate.CateId]
	appInfo.MinorCate.CateName = cateNameMap[appInfo.MinorCate.CateId]
	appInfo.SubMinorCate.CateName = cateNameMap[appInfo.SubMinorCate.CateId]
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
