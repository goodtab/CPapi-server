package admin_rss_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/rss_api"
)

type RssAdminApiImpl struct {
	rss_api.UnimplementedRssAdminApiServer
	adminCfgPath string
}

func NewRssAdminApiImpl(adminCfgPath string) *RssAdminApiImpl {
	return &RssAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *RssAdminApiImpl) AddCrawler(ctx context.Context, req *rss_api.AdminAddCrawlerRequest) (*rss_api.AdminAddCrawlerResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *RssAdminApiImpl) RenewCrawlerToken(ctx context.Context, req *rss_api.AdminRenewCrawlerTokenRequest) (*rss_api.AdminRenewCrawlerTokenResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *RssAdminApiImpl) SetCrawlerRunTime(ctx context.Context, req *rss_api.AdminSetCrawlerRunTimeRequest) (*rss_api.AdminSetCrawlerRunTimeResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *RssAdminApiImpl) ListCrawler(ctx context.Context, req *rss_api.AdminListCrawlerRequest) (*rss_api.AdminListCrawlerResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *RssAdminApiImpl) RemoveCrawler(ctx context.Context, req *rss_api.AdminRemoveCrawlerRequest) (*rss_api.AdminRemoveCrawlerResponse, error) {
	//TODO
	return nil, nil
}
