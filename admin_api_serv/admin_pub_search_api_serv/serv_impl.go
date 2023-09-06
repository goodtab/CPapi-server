package admin_pub_search_api_serv

import (
	"context"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/pub_search_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/pub_search_dao"
)

type PubSearchAdminApiImpl struct {
	pub_search_api.UnimplementedPubSearchAdminApiServer
	adminCfgPath string
}

func NewPubSearchAdminApiImpl(adminCfgPath string) *PubSearchAdminApiImpl {
	return &PubSearchAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *PubSearchAdminApiImpl) AddSiteCate(ctx context.Context, req *pub_search_api.AdminAddSiteCateRequest) (*pub_search_api.AdminAddSiteCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &pub_search_api.AdminAddSiteCateResponse{
			Code:   pub_search_api.AdminAddSiteCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &pub_search_api.AdminAddSiteCateResponse{
			Code:   pub_search_api.AdminAddSiteCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.PubSearch.AddCate {
		return &pub_search_api.AdminAddSiteCateResponse{
			Code:   pub_search_api.AdminAddSiteCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = pub_search_dao.SiteCateDao.Insert(sessCtx, &pub_search_dao.SiteCateDbItem{
			CateId:     cateId,
			CateName:   req.CateName,
			OrderIndex: req.OrderIndex,
			SiteCount:  0,
		})
		if err != nil {
			return nil, err
		}
		return &pub_search_api.AdminAddSiteCateResponse{
			Code:   pub_search_api.AdminAddSiteCateResponse_CODE_OK,
			CateId: cateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*pub_search_api.AdminAddSiteCateResponse), nil
}

func (apiImpl *PubSearchAdminApiImpl) UpdateSiteCate(ctx context.Context, req *pub_search_api.AdminUpdateSiteCateRequest) (*pub_search_api.AdminUpdateSiteCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &pub_search_api.AdminUpdateSiteCateResponse{
			Code:   pub_search_api.AdminUpdateSiteCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &pub_search_api.AdminUpdateSiteCateResponse{
			Code:   pub_search_api.AdminUpdateSiteCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.PubSearch.UpdateCate {
		return &pub_search_api.AdminUpdateSiteCateResponse{
			Code:   pub_search_api.AdminUpdateSiteCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := pub_search_dao.SiteCateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &pub_search_api.AdminUpdateSiteCateResponse{
			Code:   pub_search_api.AdminUpdateSiteCateResponse_CODE_NO_CATE,
			ErrMsg: "搜索站点分类不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = pub_search_dao.SiteCateDao.Update(sessCtx, req.CateId, req.CateName, req.OrderIndex)
		if err != nil {
			return nil, err
		}
		return &pub_search_api.AdminUpdateSiteCateResponse{
			Code: pub_search_api.AdminUpdateSiteCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*pub_search_api.AdminUpdateSiteCateResponse), nil
}

func (apiImpl *PubSearchAdminApiImpl) RemoveSiteCate(ctx context.Context, req *pub_search_api.AdminRemoveSiteCateRequest) (*pub_search_api.AdminRemoveSiteCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &pub_search_api.AdminRemoveSiteCateResponse{
			Code:   pub_search_api.AdminRemoveSiteCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &pub_search_api.AdminRemoveSiteCateResponse{
			Code:   pub_search_api.AdminRemoveSiteCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.PubSearch.RemoveCate {
		return &pub_search_api.AdminRemoveSiteCateResponse{
			Code:   pub_search_api.AdminRemoveSiteCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := pub_search_dao.SiteCateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &pub_search_api.AdminRemoveSiteCateResponse{
			Code:   pub_search_api.AdminRemoveSiteCateResponse_CODE_NO_CATE,
			ErrMsg: "搜索站点分类不存在",
		}, nil
	}

	count, err := pub_search_dao.SiteDao.CountByCate(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &pub_search_api.AdminRemoveSiteCateResponse{
			Code:   pub_search_api.AdminRemoveSiteCateResponse_CODE_HAS_SITE,
			ErrMsg: "分类中包含搜索站点",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = pub_search_dao.SiteCateDao.Remove(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		return &pub_search_api.AdminRemoveSiteCateResponse{
			Code: pub_search_api.AdminRemoveSiteCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*pub_search_api.AdminRemoveSiteCateResponse), nil
}

func (apiImpl *PubSearchAdminApiImpl) AddSite(ctx context.Context, req *pub_search_api.AdminAddSiteRequest) (*pub_search_api.AdminAddSiteResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &pub_search_api.AdminAddSiteResponse{
			Code:   pub_search_api.AdminAddSiteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &pub_search_api.AdminAddSiteResponse{
			Code:   pub_search_api.AdminAddSiteResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.PubSearch.AddSite {
		return &pub_search_api.AdminAddSiteResponse{
			Code:   pub_search_api.AdminAddSiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := pub_search_dao.SiteCateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &pub_search_api.AdminAddSiteResponse{
			Code:   pub_search_api.AdminAddSiteResponse_CODE_NO_CATE,
			ErrMsg: "搜索站点分类不存在",
		}, nil
	}

	siteId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = pub_search_dao.SiteDao.Insert(sessCtx, &pub_search_dao.SiteDbItem{
			SiteId:      siteId,
			SiteName:    req.SiteName,
			IconFileId:  req.IconFileId,
			SearchTpl:   req.SearchTpl,
			CateId:      req.CateId,
			DefaultSite: req.DefaultSite,
			UseBrowser:  req.UseBrowser,
		})
		if err != nil {
			return nil, err
		}
		count, err := pub_search_dao.SiteDao.CountByCate(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		err = pub_search_dao.SiteCateDao.UpdateSiteCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &pub_search_api.AdminAddSiteResponse{
			Code:   pub_search_api.AdminAddSiteResponse_CODE_OK,
			SiteId: siteId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*pub_search_api.AdminAddSiteResponse), nil
}

func (apiImpl *PubSearchAdminApiImpl) UpdateSite(ctx context.Context, req *pub_search_api.AdminUpdateSiteRequest) (*pub_search_api.AdminUpdateSiteResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &pub_search_api.AdminUpdateSiteResponse{
			Code:   pub_search_api.AdminUpdateSiteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &pub_search_api.AdminUpdateSiteResponse{
			Code:   pub_search_api.AdminUpdateSiteResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.PubSearch.UpdateSite {
		return &pub_search_api.AdminUpdateSiteResponse{
			Code:   pub_search_api.AdminUpdateSiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	siteItem, err := pub_search_dao.SiteDao.Get(ctx, req.SiteId)
	if err != nil {
		return &pub_search_api.AdminUpdateSiteResponse{
			Code:   pub_search_api.AdminUpdateSiteResponse_CODE_NO_SITE,
			ErrMsg: "搜索站点不存在",
		}, nil
	}
	exist, err := pub_search_dao.SiteCateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &pub_search_api.AdminUpdateSiteResponse{
			Code:   pub_search_api.AdminUpdateSiteResponse_CODE_NO_CATE,
			ErrMsg: "搜索站点分类不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = pub_search_dao.SiteDao.Update(sessCtx, req.SiteId, req.SiteName, req.IconFileId, req.SearchTpl, req.CateId, req.DefaultSite, req.UseBrowser)
		if err != nil {
			return nil, err
		}
		if siteItem.CateId != req.CateId {
			count, err := pub_search_dao.SiteDao.CountByCate(sessCtx, siteItem.CateId)
			if err != nil {
				return nil, err
			}
			err = pub_search_dao.SiteCateDao.UpdateSiteCount(sessCtx, siteItem.CateId, count)
			if err != nil {
				return nil, err
			}

			count, err = pub_search_dao.SiteDao.CountByCate(sessCtx, req.CateId)
			if err != nil {
				return nil, err
			}
			err = pub_search_dao.SiteCateDao.UpdateSiteCount(sessCtx, req.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &pub_search_api.AdminUpdateSiteResponse{
			Code: pub_search_api.AdminUpdateSiteResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*pub_search_api.AdminUpdateSiteResponse), nil
}

func (apiImpl *PubSearchAdminApiImpl) RemoveSite(ctx context.Context, req *pub_search_api.AdminRemoveSiteRequest) (*pub_search_api.AdminRemoveSiteResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &pub_search_api.AdminRemoveSiteResponse{
			Code:   pub_search_api.AdminRemoveSiteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &pub_search_api.AdminRemoveSiteResponse{
			Code:   pub_search_api.AdminRemoveSiteResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.PubSearch.RemoveSite {
		return &pub_search_api.AdminRemoveSiteResponse{
			Code:   pub_search_api.AdminRemoveSiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	siteItem, err := pub_search_dao.SiteDao.Get(ctx, req.SiteId)
	if err != nil {
		return &pub_search_api.AdminRemoveSiteResponse{
			Code:   pub_search_api.AdminRemoveSiteResponse_CODE_NO_SITE,
			ErrMsg: "搜索站点不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = pub_search_dao.SiteDao.Remove(sessCtx, req.SiteId)
		if err != nil {
			return nil, err
		}
		count, err := pub_search_dao.SiteDao.CountByCate(sessCtx, siteItem.CateId)
		if err != nil {
			return nil, err
		}
		err = pub_search_dao.SiteCateDao.UpdateSiteCount(sessCtx, siteItem.CateId, count)
		if err != nil {
			return nil, err
		}
		return &pub_search_api.AdminRemoveSiteResponse{
			Code: pub_search_api.AdminRemoveSiteResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*pub_search_api.AdminRemoveSiteResponse), nil
}
