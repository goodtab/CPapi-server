package project_app_api_serv

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_app_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_app_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectAppApiImpl struct {
	project_app_api.UnimplementedProjectAppApiServer
	webAddr string
}

func NewProjectAppApiImpl(webAddr string) *ProjectAppApiImpl {
	if !strings.HasSuffix(webAddr, "/") {
		webAddr = webAddr + "/"
	}
	return &ProjectAppApiImpl{webAddr: webAddr}
}

func (apiImpl *ProjectAppApiImpl) List(ctx context.Context, req *project_app_api.ListRequest) (*project_app_api.ListResponse, error) {
	emptyList := []*project_app_api.App{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.ListResponse{
			Code:    project_app_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:  "会话不存在",
			AppList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.ListResponse{
			Code:    project_app_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:  "项目不存在",
			AppList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.ListResponse{
			Code:    project_app_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:  "没有权限",
			AppList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	appItemList, err := project_app_dao.AppDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	appList := []*project_app_api.App{}
	for _, appItem := range appItemList {
		appList = append(appList, appItem.ToApp())
	}
	return &project_app_api.ListResponse{
		Code:    project_app_api.ListResponse_CODE_OK,
		AppList: appList,
	}, nil
}

func (apiImpl *ProjectAppApiImpl) QueryInStore(ctx context.Context, req *project_app_api.QueryInStoreRequest) (*project_app_api.QueryInStoreResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.QueryInStoreResponse{
			Code:      project_app_api.QueryInStoreResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			AppIdList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.QueryInStoreResponse{
			Code:      project_app_api.QueryInStoreResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			AppIdList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.QueryInStoreResponse{
			Code:      project_app_api.QueryInStoreResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			AppIdList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	appIdList, err := project_app_dao.AppDao.QueryAppInStore(ctx, req.ProjectId, req.AppIdInStore)
	if err != nil {
		return nil, err
	}
	return &project_app_api.QueryInStoreResponse{
		Code:      project_app_api.QueryInStoreResponse_CODE_OK,
		AppIdList: appIdList,
	}, nil
}

func (apiImpl *ProjectAppApiImpl) Add(ctx context.Context, req *project_app_api.AddRequest) (*project_app_api.AddResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.AddResponse{
			Code:   project_app_api.AddResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.BasicInfo.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.AddResponse{
			Code:   project_app_api.AddResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.AddResponse{
			Code:   project_app_api.AddResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_app_api.AddResponse{
			Code:   project_app_api.AddResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_app_api.AddResponse{
			Code:   project_app_api.AddResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	appId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_app_dao.AppDao.Insert(sessCtx, &project_app_dao.AppDbItem{
			AppId: appId,
			BasicInfo: project_app_dao.BasicAppDbItem{
				ProjectId:   req.BasicInfo.ProjectId,
				AppName:     req.BasicInfo.AppName,
				AppIconUrl:  req.BasicInfo.AppIconUrl,
				AppUrl:      req.BasicInfo.AppUrl,
				AppOpenType: uint32(req.BasicInfo.AppOpenType),
			},
			CreateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		if req.BasicInfo.AppOpenType == project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP_IN_STORE {
			err = appstore_dao.AppDao.IncInstallCount(sessCtx, req.BasicInfo.AppUrl)
			if err != nil {
				return nil, err
			}
		}
		return &project_app_api.AddResponse{
			Code:  project_app_api.AddResponse_CODE_OK,
			AppId: appId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addAddProjectAppEvent(sessionItem, req, projectItem, appId, nowTime)
	return ret.(*project_app_api.AddResponse), nil
}

func (apiImpl *ProjectAppApiImpl) Remove(ctx context.Context, req *project_app_api.RemoveRequest) (*project_app_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.RemoveResponse{
			Code:   project_app_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.RemoveResponse{
			Code:   project_app_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.RemoveResponse{
			Code:   project_app_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_app_api.RemoveResponse{
			Code:   project_app_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_app_api.RemoveResponse{
			Code:   project_app_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	appItem, err := project_app_dao.AppDao.Get(ctx, req.ProjectId, req.AppId)
	if err != nil {
		return &project_app_api.RemoveResponse{
			Code:   project_app_api.RemoveResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_app_dao.AppDao.Remove(sessCtx, req.ProjectId, req.AppId)
		if err != nil {
			return nil, err
		}
		err = project_app_dao.MinAppPermDao.Remove(sessCtx, req.AppId)
		if err != nil {
			return nil, err
		}
		return &project_app_api.RemoveResponse{
			Code: project_app_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveProjectAppEvent(sessionItem, projectItem, appItem)
	return ret.(*project_app_api.RemoveResponse), nil
}

func (apiImpl *ProjectAppApiImpl) GetTokenUrl(ctx context.Context, req *project_app_api.GetTokenUrlRequest) (*project_app_api.GetTokenUrlResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.GetTokenUrlResponse{
			Code:   project_app_api.GetTokenUrlResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.GetTokenUrlResponse{
			Code:   project_app_api.GetTokenUrlResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.GetTokenUrlResponse{
			Code:   project_app_api.GetTokenUrlResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_app_dao.AppDao.Exist(ctx, req.ProjectId, req.AppId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_app_api.GetTokenUrlResponse{
			Code:   project_app_api.GetTokenUrlResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
		}, nil
	}
	appToken := uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	err = dao.CacheDao.SetAppToken(ctx, &dao.AppTokenDbItem{
		AppToken:  appToken,
		ProjectId: req.ProjectId,
		UserId:    sessionItem.UserId,
	})
	if err != nil {
		return nil, err
	}
	return &project_app_api.GetTokenUrlResponse{
		Code: project_app_api.GetTokenUrlResponse_CODE_OK,
		Url:  fmt.Sprintf("%sapptoken/%s", apiImpl.webAddr, appToken),
	}, nil
}

func (apiImpl *ProjectAppApiImpl) SetMinAppPerm(ctx context.Context, req *project_app_api.SetMinAppPermRequest) (*project_app_api.SetMinAppPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.SetMinAppPermResponse{
			Code:   project_app_api.SetMinAppPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.SetMinAppPermResponse{
			Code:   project_app_api.SetMinAppPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.SetMinAppPermResponse{
			Code:   project_app_api.SetMinAppPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//只有管理员可以调整权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_app_api.SetMinAppPermResponse{
			Code:   project_app_api.SetMinAppPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	appItem, err := project_app_dao.AppDao.Get(ctx, req.ProjectId, req.AppId)
	if err != nil {
		return &project_app_api.SetMinAppPermResponse{
			Code:   project_app_api.SetMinAppPermResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
		}, nil
	}
	if !(appItem.BasicInfo.AppOpenType == uint32(project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP) ||
		(appItem.BasicInfo.AppOpenType == uint32(project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP_IN_STORE))) {
		return &project_app_api.SetMinAppPermResponse{
			Code:   project_app_api.SetMinAppPermResponse_CODE_NOT_MIN_APP,
			ErrMsg: "应用不是微应用",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_app_dao.MinAppPermDao.Set(sessCtx, &project_app_dao.MinAppPermDbItem{
			AppId: req.AppId,
			NetPerm: project_app_dao.MinAppNetPermDbItem{
				CrossDomainHttp: req.Perm.NetPerm.CrossDomainHttp,
				ProxyRedis:      req.Perm.NetPerm.ProxyRedis,
				ProxyMysql:      req.Perm.NetPerm.ProxyMysql,
				ProxyPostGres:   req.Perm.NetPerm.ProxyPostGres,
				ProxyMongo:      req.Perm.NetPerm.ProxyMongo,
				ProxySsh:        req.Perm.NetPerm.ProxySsh,
				NetUtil:         req.Perm.NetPerm.NetUtil,
			},
			MemberPerm: project_app_dao.MinAppMemberPermDbItem{
				ListMember:      req.Perm.MemberPerm.ListMember,
				ListGoalHistory: req.Perm.MemberPerm.ListGoalHistory,
			},
			IssuePerm: project_app_dao.MinAppIssuePermDbItem{
				ListMyTask:  req.Perm.IssuePerm.ListMyTask,
				ListAllTask: req.Perm.IssuePerm.ListAllTask,
				ListMyBug:   req.Perm.IssuePerm.ListMyBug,
				ListAllBug:  req.Perm.IssuePerm.ListAllBug,
			},
			EventPerm: project_app_dao.MinAppEventPermDbItem{
				ListMyEvent:  req.Perm.EventPerm.ListMyEvent,
				ListAllEvent: req.Perm.EventPerm.ListAllEvent,
			},
			FsPerm: project_app_dao.MinAppFsPermDbItem{
				ReadFile:  req.Perm.FsPerm.ReadFile,
				WriteFile: req.Perm.FsPerm.WriteFile,
			},
			ExtraPerm: project_app_dao.MinAppExtraPermDbItem{
				CrossOriginIsolated: req.Perm.ExtraPerm.CrossOriginIsolated,
				OpenBrowser:         req.Perm.ExtraPerm.OpenBrowser,
			},
		})
		if err != nil {
			return nil, err
		}
		return &project_app_api.SetMinAppPermResponse{
			Code: project_app_api.SetMinAppPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_app_api.SetMinAppPermResponse), nil
}

func (apiImpl *ProjectAppApiImpl) GetMinAppPerm(ctx context.Context, req *project_app_api.GetMinAppPermRequest) (*project_app_api.GetMinAppPermResponse, error) {
	emptyPerm := &project_app_api.MinAppPerm{
		NetPerm:    &project_app_api.MinAppNetPerm{},
		MemberPerm: &project_app_api.MinAppMemberPerm{},
		IssuePerm:  &project_app_api.MinAppIssuePerm{},
		EventPerm:  &project_app_api.MinAppEventPerm{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_app_api.GetMinAppPermResponse{
			Code:   project_app_api.GetMinAppPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Perm:   emptyPerm,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_app_api.GetMinAppPermResponse{
			Code:   project_app_api.GetMinAppPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Perm:   emptyPerm,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_app_api.GetMinAppPermResponse{
			Code:   project_app_api.GetMinAppPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Perm:   emptyPerm,
		}, nil
	} else if err != nil {
		return nil, err
	}
	appItem, err := project_app_dao.AppDao.Get(ctx, req.ProjectId, req.AppId)
	if err != nil {
		return &project_app_api.GetMinAppPermResponse{
			Code:   project_app_api.GetMinAppPermResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
			Perm:   emptyPerm,
		}, nil
	}
	if !(appItem.BasicInfo.AppOpenType == uint32(project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP) ||
		(appItem.BasicInfo.AppOpenType == uint32(project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP_IN_STORE))) {
		return &project_app_api.GetMinAppPermResponse{
			Code:   project_app_api.GetMinAppPermResponse_CODE_NOT_MIN_APP,
			ErrMsg: "应用不是微应用",
			Perm:   emptyPerm,
		}, nil
	}

	permItem, err := project_app_dao.MinAppPermDao.Get(ctx, req.AppId)
	if err != nil {
		return &project_app_api.GetMinAppPermResponse{
			Code: project_app_api.GetMinAppPermResponse_CODE_OK,
			Perm: emptyPerm,
		}, nil
	}

	return &project_app_api.GetMinAppPermResponse{
		Code: project_app_api.GetMinAppPermResponse_CODE_OK,
		Perm: permItem.ToMinAppPerm(),
	}, nil
}
