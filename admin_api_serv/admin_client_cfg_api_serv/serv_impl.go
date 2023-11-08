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
