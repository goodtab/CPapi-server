package user_app_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/user_app_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_app_dao"
)

type UserAppApiImpl struct {
	user_app_api.UnimplementedUserAppApiServer
}

func (apiImpl *UserAppApiImpl) List(ctx context.Context, req *user_app_api.ListRequest) (*user_app_api.ListResponse, error) {
	emptyList := []*user_app_api.App{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_app_api.ListResponse{
			Code:    user_app_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:  "会话不存在",
			AppList: emptyList,
		}, nil
	}

	appItemList, err := user_app_dao.AppDao.List(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	appList := []*user_app_api.App{}
	for _, appItem := range appItemList {
		appList = append(appList, appItem.ToApp())
	}
	return &user_app_api.ListResponse{
		Code:    user_app_api.ListResponse_CODE_OK,
		AppList: appList,
	}, nil
}

func (apiImpl *UserAppApiImpl) Get(ctx context.Context, req *user_app_api.GetRequest) (*user_app_api.GetResponse, error) {
	emptyApp := &user_app_api.App{
		BasicInfo: &user_app_api.BasicApp{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_app_api.GetResponse{
			Code:   user_app_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			App:    emptyApp,
		}, nil
	}
	appItem, err := user_app_dao.AppDao.Get(ctx, sessionItem.UserId, req.AppId)
	if err != nil {
		return &user_app_api.GetResponse{
			Code:   user_app_api.GetResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
			App:    emptyApp,
		}, nil
	}
	return &user_app_api.GetResponse{
		Code: user_app_api.GetResponse_CODE_OK,
		App:  appItem.ToApp(),
	}, nil
}

func (apiImpl *UserAppApiImpl) QueryInStore(ctx context.Context, req *user_app_api.QueryInStoreRequest) (*user_app_api.QueryInStoreResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_app_api.QueryInStoreResponse{
			Code:      user_app_api.QueryInStoreResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			AppIdList: emptyList,
		}, nil
	}

	appIdList, err := user_app_dao.AppDao.QueryAppInStore(ctx, sessionItem.UserId, req.AppIdInStore)
	if err != nil {
		return nil, err
	}
	return &user_app_api.QueryInStoreResponse{
		Code:      user_app_api.QueryInStoreResponse_CODE_OK,
		AppIdList: appIdList,
	}, nil
}

func (apiImpl *UserAppApiImpl) Add(ctx context.Context, req *user_app_api.AddRequest) (*user_app_api.AddResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_app_api.AddResponse{
			Code:   user_app_api.AddResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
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
		err = user_app_dao.AppDao.Insert(sessCtx, &user_app_dao.AppDbItem{
			AppId:  appId,
			UserId: sessionItem.UserId,
			BasicInfo: user_app_dao.BasicAppDbItem{
				AppName:      req.BasicInfo.AppName,
				IconFileId:   req.BasicInfo.IconFileId,
				AppIdInStore: req.BasicInfo.AppIdInStore,
			},
			CreateTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = appstore_dao.AppDao.IncInstallCount(sessCtx, req.BasicInfo.AppIdInStore)
		if err != nil {
			return nil, err
		}
		return &user_app_api.AddResponse{
			Code:  user_app_api.AddResponse_CODE_OK,
			AppId: appId,
		}, nil
	})

	if err != nil {
		return nil, err
	}

	return ret.(*user_app_api.AddResponse), nil
}

func (apiImpl *UserAppApiImpl) Remove(ctx context.Context, req *user_app_api.RemoveRequest) (*user_app_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_app_api.RemoveResponse{
			Code:   user_app_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := user_app_dao.AppDao.Exist(ctx, sessionItem.UserId, req.AppId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_app_api.RemoveResponse{
			Code:   user_app_api.RemoveResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_app_dao.AppDao.Remove(sessCtx, sessionItem.UserId, req.AppId)
		if err != nil {
			return nil, err
		}
		return &user_app_api.RemoveResponse{
			Code: user_app_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_app_api.RemoveResponse), nil
}
