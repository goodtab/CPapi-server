package client_cfg_admin_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/admin-proto-gen-go/client_cfg_admin"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/client_cfg_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ClientCfgAdminApiImpl struct {
	client_cfg_admin.UnimplementedClientCfgAdminApiServer
	adminSecret string
}

func NewClientCfgAdminApiImpl(secret string) *ClientCfgAdminApiImpl {
	return &ClientCfgAdminApiImpl{adminSecret: secret}
}

func (apiImpl *ClientCfgAdminApiImpl) ListExtraMenu(ctx context.Context, req *client_cfg_admin.ListExtraMenuRequest) (*client_cfg_admin.ListExtraMenuResponse, error) {
	emptyList := []*client_cfg_admin.ExtraMenuItem{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &client_cfg_admin.ListExtraMenuResponse{
			Code:     client_cfg_admin.ListExtraMenuResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			ItemList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &client_cfg_admin.ListExtraMenuResponse{
			Code:     client_cfg_admin.ListExtraMenuResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			ItemList: emptyList,
		}, nil
	}

	menuItemList, err := client_cfg_dao.ExtraMenuDao.List(ctx)
	if err != nil {
		return nil, err
	}
	menuList := []*client_cfg_admin.ExtraMenuItem{}
	for _, menuItem := range menuItemList {
		menuList = append(menuList, menuItem.ToExtraMenuAdminItem())
	}
	return &client_cfg_admin.ListExtraMenuResponse{
		Code:     client_cfg_admin.ListExtraMenuResponse_CODE_OK,
		ItemList: menuList,
	}, nil
}

func (apiImpl *ClientCfgAdminApiImpl) AddExtraMenu(ctx context.Context, req *client_cfg_admin.AddExtraMenuRequest) (*client_cfg_admin.AddExtraMenuResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &client_cfg_admin.AddExtraMenuResponse{
			Code:   client_cfg_admin.AddExtraMenuResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &client_cfg_admin.AddExtraMenuResponse{
			Code:   client_cfg_admin.AddExtraMenuResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	menuId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.ExtraMenuDao.Insert(sessCtx, &client_cfg_dao.ExtraMenuDbItem{
			MenuId:    menuId,
			Name:      req.BasicInfo.Name,
			Url:       req.BasicInfo.Url,
			TimeStamp: time.Now().UnixNano() / 1e6,
		})
		if err != nil {
			return nil, err
		}
		return &client_cfg_admin.AddExtraMenuResponse{
			Code:   client_cfg_admin.AddExtraMenuResponse_CODE_OK,
			MenuId: menuId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_admin.AddExtraMenuResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) RemoveExtraMenu(ctx context.Context, req *client_cfg_admin.RemoveExtraMenuRequest) (*client_cfg_admin.RemoveExtraMenuResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &client_cfg_admin.RemoveExtraMenuResponse{
			Code:   client_cfg_admin.RemoveExtraMenuResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &client_cfg_admin.RemoveExtraMenuResponse{
			Code:   client_cfg_admin.RemoveExtraMenuResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	//检查菜单项是否存在
	exist, err := client_cfg_dao.ExtraMenuDao.Exist(ctx, req.MenuId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &client_cfg_admin.RemoveExtraMenuResponse{
			Code:   client_cfg_admin.RemoveExtraMenuResponse_CODE_NO_MENU,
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
		return &client_cfg_admin.RemoveExtraMenuResponse{
			Code: client_cfg_admin.RemoveExtraMenuResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_admin.RemoveExtraMenuResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) ListAd(ctx context.Context, req *client_cfg_admin.ListAdRequest) (*client_cfg_admin.ListAdResponse, error) {
	emptyList := []*client_cfg_admin.AdItem{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &client_cfg_admin.ListAdResponse{
			Code:     client_cfg_admin.ListAdResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			ItemList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &client_cfg_admin.ListAdResponse{
			Code:     client_cfg_admin.ListAdResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			ItemList: emptyList,
		}, nil
	}

	adItemList, err := client_cfg_dao.AdDao.List(ctx)
	if err != nil {
		return nil, err
	}
	adList := []*client_cfg_admin.AdItem{}
	for _, adItem := range adItemList {
		adList = append(adList, adItem.ToAdAdminItem())
	}
	return &client_cfg_admin.ListAdResponse{
		Code:     client_cfg_admin.ListAdResponse_CODE_OK,
		ItemList: adList,
	}, nil
}

func (apiImpl *ClientCfgAdminApiImpl) AddAd(ctx context.Context, req *client_cfg_admin.AddAdRequest) (*client_cfg_admin.AddAdResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &client_cfg_admin.AddAdResponse{
			Code:   client_cfg_admin.AddAdResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &client_cfg_admin.AddAdResponse{
			Code:   client_cfg_admin.AddAdResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	adId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = client_cfg_dao.AdDao.Insert(sessCtx, &client_cfg_dao.AdDbItem{
			AdId:      adId,
			Url:       req.BasicInfo.Url,
			ImgUrl:    req.BasicInfo.ImgUrl,
			TimeStamp: time.Now().UnixNano() / 1e6,
		})
		if err != nil {
			return nil, err
		}
		return &client_cfg_admin.AddAdResponse{
			Code: client_cfg_admin.AddAdResponse_CODE_OK,
			AdId: adId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_admin.AddAdResponse), nil
}

func (apiImpl *ClientCfgAdminApiImpl) RemoveAd(ctx context.Context, req *client_cfg_admin.RemoveAdRequest) (*client_cfg_admin.RemoveAdResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &client_cfg_admin.RemoveAdResponse{
			Code:   client_cfg_admin.RemoveAdResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &client_cfg_admin.RemoveAdResponse{
			Code:   client_cfg_admin.RemoveAdResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	//检查广告是否存在
	exist, err := client_cfg_dao.AdDao.Exist(ctx, req.AdId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &client_cfg_admin.RemoveAdResponse{
			Code:   client_cfg_admin.RemoveAdResponse_CODE_NO_AD,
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
		return &client_cfg_admin.RemoveAdResponse{
			Code: client_cfg_admin.RemoveAdResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*client_cfg_admin.RemoveAdResponse), nil
}
