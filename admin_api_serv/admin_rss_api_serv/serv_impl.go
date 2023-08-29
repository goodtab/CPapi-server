package admin_rss_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/rss_dao"
)

type RssAdminApiImpl struct {
	rss_api.UnimplementedRssAdminApiServer
	adminCfgPath string
}

func NewRssAdminApiImpl(adminCfgPath string) *RssAdminApiImpl {
	return &RssAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *RssAdminApiImpl) AddCrawler(ctx context.Context, req *rss_api.AdminAddCrawlerRequest) (*rss_api.AdminAddCrawlerResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &rss_api.AdminAddCrawlerResponse{
			Code:   rss_api.AdminAddCrawlerResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &rss_api.AdminAddCrawlerResponse{
			Code:   rss_api.AdminAddCrawlerResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Rss.AddCrawler {
		return &rss_api.AdminAddCrawlerResponse{
			Code:   rss_api.AdminAddCrawlerResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := rss_dao.CrawlerDao.Exist(ctx, req.Crawler.CrawlerId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &rss_api.AdminAddCrawlerResponse{
			Code:   rss_api.AdminAddCrawlerResponse_CODE_CRAWLER_EXIST,
			ErrMsg: "爬虫已存在",
		}, nil
	}

	now := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = rss_dao.CrawlerDao.Insert(sessCtx, &rss_dao.CrawlerDbItem{
			CrawlerId:        req.Crawler.CrawlerId,
			Token:            req.Crawler.Token,
			RunTimeOfDayList: req.Crawler.RunTimeOfDayList,
			TimeStamp:        now,
		})
		if err != nil {
			return nil, err
		}
		return &rss_api.AdminAddCrawlerResponse{
			Code: rss_api.AdminAddCrawlerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AdminAddCrawlerResponse), nil
}

func (apiImpl *RssAdminApiImpl) RenewCrawlerToken(ctx context.Context, req *rss_api.AdminRenewCrawlerTokenRequest) (*rss_api.AdminRenewCrawlerTokenResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &rss_api.AdminRenewCrawlerTokenResponse{
			Code:   rss_api.AdminRenewCrawlerTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &rss_api.AdminRenewCrawlerTokenResponse{
			Code:   rss_api.AdminRenewCrawlerTokenResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Rss.UpateCrawler {
		return &rss_api.AdminRenewCrawlerTokenResponse{
			Code:   rss_api.AdminRenewCrawlerTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := rss_dao.CrawlerDao.Exist(ctx, req.CrawlerId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &rss_api.AdminRenewCrawlerTokenResponse{
			Code:   rss_api.AdminRenewCrawlerTokenResponse_CODE_NO_CRAWLER,
			ErrMsg: "爬虫不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = rss_dao.CrawlerDao.UpdateToken(sessCtx, req.CrawlerId, req.Token)
		if err != nil {
			return nil, err
		}
		return &rss_api.AdminRenewCrawlerTokenResponse{
			Code: rss_api.AdminRenewCrawlerTokenResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AdminRenewCrawlerTokenResponse), nil
}

func (apiImpl *RssAdminApiImpl) SetCrawlerRunTime(ctx context.Context, req *rss_api.AdminSetCrawlerRunTimeRequest) (*rss_api.AdminSetCrawlerRunTimeResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &rss_api.AdminSetCrawlerRunTimeResponse{
			Code:   rss_api.AdminSetCrawlerRunTimeResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &rss_api.AdminSetCrawlerRunTimeResponse{
			Code:   rss_api.AdminSetCrawlerRunTimeResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Rss.UpateCrawler {
		return &rss_api.AdminSetCrawlerRunTimeResponse{
			Code:   rss_api.AdminSetCrawlerRunTimeResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := rss_dao.CrawlerDao.Exist(ctx, req.CrawlerId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &rss_api.AdminSetCrawlerRunTimeResponse{
			Code:   rss_api.AdminSetCrawlerRunTimeResponse_CODE_NO_CRAWLER,
			ErrMsg: "爬虫不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = rss_dao.CrawlerDao.UpdateRunTime(sessCtx, req.CrawlerId, req.RunTimeOfDayList)
		if err != nil {
			return nil, err
		}
		return &rss_api.AdminSetCrawlerRunTimeResponse{
			Code: rss_api.AdminSetCrawlerRunTimeResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AdminSetCrawlerRunTimeResponse), nil
}

func (apiImpl *RssAdminApiImpl) ListCrawler(ctx context.Context, req *rss_api.AdminListCrawlerRequest) (*rss_api.AdminListCrawlerResponse, error) {
	emptyList := []*rss_api.Crawler{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &rss_api.AdminListCrawlerResponse{
			Code:        rss_api.AdminListCrawlerResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			CrawlerList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &rss_api.AdminListCrawlerResponse{
			Code:        rss_api.AdminListCrawlerResponse_CODE_NOT_AUTH,
			ErrMsg:      "未授权会话",
			CrawlerList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Rss.Read {
		return &rss_api.AdminListCrawlerResponse{
			Code:        rss_api.AdminListCrawlerResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			CrawlerList: emptyList,
		}, nil
	}

	crawlerItemList, err := rss_dao.CrawlerDao.List(ctx)
	if err != nil {
		return nil, err
	}
	crawlerList := []*rss_api.Crawler{}
	for _, crawlerItem := range crawlerItemList {
		crawlerList = append(crawlerList, crawlerItem.ToCrawler())
	}
	return &rss_api.AdminListCrawlerResponse{
		Code:        rss_api.AdminListCrawlerResponse_CODE_OK,
		CrawlerList: crawlerList,
	}, nil
}

func (apiImpl *RssAdminApiImpl) RemoveCrawler(ctx context.Context, req *rss_api.AdminRemoveCrawlerRequest) (*rss_api.AdminRemoveCrawlerResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &rss_api.AdminRemoveCrawlerResponse{
			Code:   rss_api.AdminRemoveCrawlerResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &rss_api.AdminRemoveCrawlerResponse{
			Code:   rss_api.AdminRemoveCrawlerResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Rss.RemoveCrawler {
		return &rss_api.AdminRemoveCrawlerResponse{
			Code:   rss_api.AdminRemoveCrawlerResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := rss_dao.CrawlerDao.Exist(ctx, req.CrawlerId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &rss_api.AdminRemoveCrawlerResponse{
			Code:   rss_api.AdminRemoveCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg: "爬虫不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = rss_dao.CrawlerDao.Remove(sessCtx, req.CrawlerId)
		if err != nil {
			return nil, err
		}
		return &rss_api.AdminRemoveCrawlerResponse{
			Code: rss_api.AdminRemoveCrawlerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AdminRemoveCrawlerResponse), nil
}
