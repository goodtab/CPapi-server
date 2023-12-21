package pub_search_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/pub_search_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/pub_search_api"
	"go.uber.org/zap"
)

type PubSearchApiImpl struct {
	pub_search_api.UnimplementedPubSearchApiServer
	logger *zap.Logger
}

func NewPubSearchApiImpl(logger *zap.Logger) *PubSearchApiImpl {
	return &PubSearchApiImpl{logger: logger}
}

func (apiImpl *PubSearchApiImpl) ListSiteCate(ctx context.Context, req *pub_search_api.ListSiteCateRequest) (*pub_search_api.ListSiteCateResponse, error) {
	cateItemList, err := pub_search_dao.SiteCateDao.List(ctx)
	if err != nil {
		return nil, err
	}

	cateList := []*pub_search_api.SiteCate{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToSiteCate())
	}
	return &pub_search_api.ListSiteCateResponse{
		Code:     pub_search_api.ListSiteCateResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *PubSearchApiImpl) ListSite(ctx context.Context, req *pub_search_api.ListSiteRequest) (*pub_search_api.ListSiteResponse, error) {
	siteItemList, err := pub_search_dao.SiteDao.List(ctx, req.FilterByCateId, req.CateId)
	if err != nil {
		return nil, err
	}
	cateNameMap := map[string]string{}
	cateItemList, err := pub_search_dao.SiteCateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}

	siteList := []*pub_search_api.Site{}
	for _, siteItem := range siteItemList {
		site := siteItem.ToSite()
		site.CateName = cateNameMap[site.CateId]
		siteList = append(siteList, site)
	}
	return &pub_search_api.ListSiteResponse{
		Code:     pub_search_api.ListSiteResponse_CODE_OK,
		SiteList: siteList,
	}, nil
}

func (apiImpl *PubSearchApiImpl) GetSite(ctx context.Context, req *pub_search_api.GetSiteRequest) (*pub_search_api.GetSiteResponse, error) {
	emptySite := &pub_search_api.Site{}

	siteItem, err := pub_search_dao.SiteDao.Get(ctx, req.SiteId)
	if err != nil {
		return &pub_search_api.GetSiteResponse{
			Code:   pub_search_api.GetSiteResponse_CODE_NO_SITE,
			ErrMsg: "搜索站点不存在",
			Site:   emptySite,
		}, nil
	}
	cateItem, err := pub_search_dao.SiteCateDao.Get(ctx, siteItem.CateId)
	if err != nil {
		return nil, err
	}
	site := siteItem.ToSite()
	site.CateName = cateItem.CateName

	return &pub_search_api.GetSiteResponse{
		Code: pub_search_api.GetSiteResponse_CODE_OK,
		Site: site,
	}, nil
}
