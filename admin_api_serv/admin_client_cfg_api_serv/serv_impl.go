package admin_client_cfg_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/client_cfg_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/client_cfg_dao"
)

type ClientCfgAdminApiImpl struct {
	client_cfg_api.UnimplementedClientCfgAdminApiServer
	adminCfgPath string
}

func NewClientCfgAdminApiImpl(adminCfgPath string) *ClientCfgAdminApiImpl {
	return &ClientCfgAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *ClientCfgAdminApiImpl) ListExtraMenu(ctx context.Context, req *client_cfg_api.AdminListExtraMenuRequest) (*client_cfg_api.AdminListExtraMenuResponse, error) {
	emptyList := []*client_cfg_api.ExtraMenuItem{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminListExtraMenuResponse{
			Code:     client_cfg_api.AdminListExtraMenuResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			MenuList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminListExtraMenuResponse{
			Code:     client_cfg_api.AdminListExtraMenuResponse_CODE_NOT_AUTH,
			ErrMsg:   "未授权会话",
			MenuList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Menu.Read {
		return &client_cfg_api.AdminListExtraMenuResponse{
			Code:     client_cfg_api.AdminListExtraMenuResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			MenuList: emptyList,
		}, nil
	}

	menuItemList, err := client_cfg_dao.ExtraMenuDao.List(ctx)
	if err != nil {
		return nil, err
	}

	menuList := []*client_cfg_api.ExtraMenuItem{}
	for _, menuItem := range menuItemList {
		menuList = append(menuList, menuItem.ToExtraMenuItem())
	}
	return &client_cfg_api.AdminListExtraMenuResponse{
		Code:     client_cfg_api.AdminListExtraMenuResponse_CODE_OK,
		MenuList: menuList,
	}, nil
}

func (apiImpl *ClientCfgAdminApiImpl) SetExtraMenuWeight(ctx context.Context, req *client_cfg_api.AdminSetExtraMenuWeightRequest) (*client_cfg_api.AdminSetExtraMenuWeightResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminSetExtraMenuWeightResponse{
			Code:   client_cfg_api.AdminSetExtraMenuWeightResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminSetExtraMenuWeightResponse{
			Code:   client_cfg_api.AdminSetExtraMenuWeightResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Menu.SetWeight {
		return &client_cfg_api.AdminSetExtraMenuWeightResponse{
			Code:   client_cfg_api.AdminSetExtraMenuWeightResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := client_cfg_dao.ExtraMenuDao.Exist(ctx, req.MenuId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &client_cfg_api.AdminSetExtraMenuWeightResponse{
			Code:   client_cfg_api.AdminSetExtraMenuWeightResponse_CODE_NO_MENU,
			ErrMsg: "菜单项不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.ExtraMenuDao.UpdateWeight(sessCtx, req.MenuId, req.Weight)
		if err != nil {
			return nil, err
		}
		return &client_cfg_api.AdminSetExtraMenuWeightResponse{
			Code: client_cfg_api.AdminSetExtraMenuWeightResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_api.AdminSetExtraMenuWeightResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) AddExtraMenu(ctx context.Context, req *client_cfg_api.AdminAddExtraMenuRequest) (*client_cfg_api.AdminAddExtraMenuResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminAddExtraMenuResponse{
			Code:   client_cfg_api.AdminAddExtraMenuResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminAddExtraMenuResponse{
			Code:   client_cfg_api.AdminAddExtraMenuResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Menu.Add {
		return &client_cfg_api.AdminAddExtraMenuResponse{
			Code:   client_cfg_api.AdminAddExtraMenuResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	menuId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.ExtraMenuDao.Insert(sessCtx, &client_cfg_dao.ExtraMenuDbItem{
			MenuId:    menuId,
			Name:      req.Name,
			Url:       req.Url,
			TimeStamp: nowTime,
			Weight:    req.Weight,
		})
		if err != nil {
			return nil, err
		}
		return &client_cfg_api.AdminAddExtraMenuResponse{
			Code:   client_cfg_api.AdminAddExtraMenuResponse_CODE_OK,
			MenuId: menuId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_api.AdminAddExtraMenuResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) RemoveExtraMenu(ctx context.Context, req *client_cfg_api.AdminRemoveExtraMenuRequest) (*client_cfg_api.AdminRemoveExtraMenuResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminRemoveExtraMenuResponse{
			Code:   client_cfg_api.AdminRemoveExtraMenuResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminRemoveExtraMenuResponse{
			Code:   client_cfg_api.AdminRemoveExtraMenuResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Menu.Remove {
		return &client_cfg_api.AdminRemoveExtraMenuResponse{
			Code:   client_cfg_api.AdminRemoveExtraMenuResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := client_cfg_dao.ExtraMenuDao.Exist(ctx, req.MenuId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &client_cfg_api.AdminRemoveExtraMenuResponse{
			Code:   client_cfg_api.AdminRemoveExtraMenuResponse_CODE_NO_MENU,
			ErrMsg: "菜单项不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.ExtraMenuDao.Remove(sessCtx, req.MenuId)
		if err != nil {
			return nil, err
		}
		return &client_cfg_api.AdminRemoveExtraMenuResponse{
			Code: client_cfg_api.AdminRemoveExtraMenuResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_api.AdminRemoveExtraMenuResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) ListAd(ctx context.Context, req *client_cfg_api.AdminListAdRequest) (*client_cfg_api.AdminListAdResponse, error) {
	emptyList := []*client_cfg_api.AdItem{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminListAdResponse{
			Code:   client_cfg_api.AdminListAdResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			AdList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminListAdResponse{
			Code:   client_cfg_api.AdminListAdResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
			AdList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Ad.Read {
		return &client_cfg_api.AdminListAdResponse{
			Code:   client_cfg_api.AdminListAdResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			AdList: emptyList,
		}, nil
	}

	adItemList, err := client_cfg_dao.AdDao.List(ctx)
	if err != nil {
		return nil, err
	}

	adList := []*client_cfg_api.AdItem{}
	for _, adItem := range adItemList {
		adList = append(adList, adItem.ToAdItem())
	}
	return &client_cfg_api.AdminListAdResponse{
		Code:   client_cfg_api.AdminListAdResponse_CODE_OK,
		AdList: adList,
	}, nil
}

func (apiImpl *ClientCfgAdminApiImpl) SetAdWeight(ctx context.Context, req *client_cfg_api.AdminSetAdWeightRequest) (*client_cfg_api.AdminSetAdWeightResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminSetAdWeightResponse{
			Code:   client_cfg_api.AdminSetAdWeightResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminSetAdWeightResponse{
			Code:   client_cfg_api.AdminSetAdWeightResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Ad.SetWeight {
		return &client_cfg_api.AdminSetAdWeightResponse{
			Code:   client_cfg_api.AdminSetAdWeightResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := client_cfg_dao.AdDao.Exist(ctx, req.AdId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &client_cfg_api.AdminSetAdWeightResponse{
			Code:   client_cfg_api.AdminSetAdWeightResponse_CODE_NO_AD,
			ErrMsg: "广告不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.AdDao.UpdateWeight(sessCtx, req.AdId, req.Weight)
		if err != nil {
			return nil, err
		}
		return &client_cfg_api.AdminSetAdWeightResponse{
			Code: client_cfg_api.AdminSetAdWeightResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_api.AdminSetAdWeightResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) AddAd(ctx context.Context, req *client_cfg_api.AdminAddAdRequest) (*client_cfg_api.AdminAddAdResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminAddAdResponse{
			Code:   client_cfg_api.AdminAddAdResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminAddAdResponse{
			Code:   client_cfg_api.AdminAddAdResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Ad.Add {
		return &client_cfg_api.AdminAddAdResponse{
			Code:   client_cfg_api.AdminAddAdResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	adId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.AdDao.Insert(sessCtx, &client_cfg_dao.AdDbItem{
			AdId:      adId,
			Url:       req.Url,
			ImgUrl:    req.ImgUrl,
			TimeStamp: nowTime,
			Weight:    req.Weight,
		})
		if err != nil {
			return nil, err
		}
		return &client_cfg_api.AdminAddAdResponse{
			Code: client_cfg_api.AdminAddAdResponse_CODE_OK,
			AdId: adId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_api.AdminAddAdResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) RemoveAd(ctx context.Context, req *client_cfg_api.AdminRemoveAdRequest) (*client_cfg_api.AdminRemoveAdResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &client_cfg_api.AdminRemoveAdResponse{
			Code:   client_cfg_api.AdminRemoveAdResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &client_cfg_api.AdminRemoveAdResponse{
			Code:   client_cfg_api.AdminRemoveAdResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Ad.Remove {
		return &client_cfg_api.AdminRemoveAdResponse{
			Code:   client_cfg_api.AdminRemoveAdResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := client_cfg_dao.AdDao.Exist(ctx, req.AdId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &client_cfg_api.AdminRemoveAdResponse{
			Code:   client_cfg_api.AdminRemoveAdResponse_CODE_NO_AD,
			ErrMsg: "广告不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.AdDao.Remove(sessCtx, req.AdId)
		if err != nil {
			return nil, err
		}
		return &client_cfg_api.AdminRemoveAdResponse{
			Code: client_cfg_api.AdminRemoveAdResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_api.AdminRemoveAdResponse), nil
}
