package pub_search_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/pub_search_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/pub_search_api"
	"go.uber.org/zap"
)

func (apiImpl *PubSearchApiImpl) ListMySite(ctx context.Context, req *pub_search_api.ListMySiteRequest) (*pub_search_api.ListMySiteResponse, error) {
	emptyList := []*pub_search_api.Site{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &pub_search_api.ListMySiteResponse{
			Code:     pub_search_api.ListMySiteResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			SiteList: emptyList,
		}, nil
	}
	exist, err := pub_search_dao.UserSiteDao.Exist(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}

	var siteItemList []*pub_search_dao.SiteDbItem
	if exist {
		userSitemItem, err := pub_search_dao.UserSiteDao.Get(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		siteItemList, err = pub_search_dao.SiteDao.ListById(ctx, userSitemItem.SiteIdList)
		if err != nil {
			return nil, err
		}
	}
	if len(siteItemList) == 0 {
		siteItemList, err = pub_search_dao.SiteDao.ListDefault(ctx)
		if err != nil {
			return nil, err
		}
	}

	//加载分类信息
	cateNameMap := map[string]string{}
	cateItemList, err := pub_search_dao.SiteCateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}

	//生成结果
	siteList := []*pub_search_api.Site{}
	for _, siteItem := range siteItemList {
		site := siteItem.ToSite()
		site.CateName = cateNameMap[siteItem.CateId]
		siteList = append(siteList, site)
	}

	return &pub_search_api.ListMySiteResponse{
		Code:     pub_search_api.ListMySiteResponse_CODE_OK,
		SiteList: siteList,
	}, nil
}

func (apiImpl *PubSearchApiImpl) SetMySite(ctx context.Context, req *pub_search_api.SetMySiteRequest) (*pub_search_api.SetMySiteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &pub_search_api.SetMySiteResponse{
			Code:   pub_search_api.SetMySiteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	exist, err := pub_search_dao.UserSiteDao.Exist(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		err = pub_search_dao.UserSiteDao.Update(ctx, sessionItem.UserId, req.SiteIdList)
		if err != nil {
			return nil, err
		}
	} else {
		err = pub_search_dao.UserSiteDao.Insert(ctx, &pub_search_dao.UserSiteDbItem{
			UserId:     sessionItem.UserId,
			SiteIdList: req.SiteIdList,
		})
		if err != nil {
			return nil, err
		}
	}
	return &pub_search_api.SetMySiteResponse{
		Code: pub_search_api.SetMySiteResponse_CODE_OK,
	}, nil
}

func (apiImpl *PubSearchApiImpl) AddSearchHistory(ctx context.Context, req *pub_search_api.AddSearchHistoryRequest) (*pub_search_api.AddSearchHistoryResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &pub_search_api.AddSearchHistoryResponse{
			Code:   pub_search_api.AddSearchHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	if apiImpl.logger != nil {
		apiImpl.logger.Info("pubSearch", zap.String("userId", sessionItem.UserId), zap.String("userName", sessionItem.UserName), zap.String("searchStr", req.SearchStr))
	}

	exist, err := pub_search_dao.UserHistoryDao.Exist(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		historyItem, err := pub_search_dao.UserHistoryDao.Get(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		searchStrExist := false
		for _, searchStr := range historyItem.SearchStrList {
			if searchStr == req.SearchStr {
				searchStrExist = true
				break
			}
		}
		if searchStrExist {
			return &pub_search_api.AddSearchHistoryResponse{
				Code: pub_search_api.AddSearchHistoryResponse_CODE_OK,
			}, nil
		}
		searchStrList := historyItem.SearchStrList
		searchStrList = append(searchStrList, req.SearchStr)
		if len(searchStrList) > 100 {
			searchStrList = searchStrList[len(searchStrList)-100:]
		}
		err = pub_search_dao.UserHistoryDao.Update(ctx, sessionItem.UserId, searchStrList)
		if err != nil {
			return nil, err
		}
	} else {
		err = pub_search_dao.UserHistoryDao.Insert(ctx, &pub_search_dao.UserHistoryDbItem{
			UserId:        sessionItem.UserId,
			SearchStrList: []string{req.SearchStr},
		})
		if err != nil {
			return nil, err
		}
	}
	return &pub_search_api.AddSearchHistoryResponse{
		Code: pub_search_api.AddSearchHistoryResponse_CODE_OK,
	}, nil
}

func (apiImpl *PubSearchApiImpl) GetSearchHistory(ctx context.Context, req *pub_search_api.GetSearchHistoryRequest) (*pub_search_api.GetSearchHistoryResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &pub_search_api.GetSearchHistoryResponse{
			Code:          pub_search_api.GetSearchHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg:        "会话不存在",
			SearchStrList: emptyList,
		}, nil
	}

	exist, err := pub_search_dao.UserHistoryDao.Exist(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		historyItem, err := pub_search_dao.UserHistoryDao.Get(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &pub_search_api.GetSearchHistoryResponse{
			Code:          pub_search_api.GetSearchHistoryResponse_CODE_OK,
			SearchStrList: historyItem.SearchStrList,
		}, nil
	} else {
		return &pub_search_api.GetSearchHistoryResponse{
			Code:          pub_search_api.GetSearchHistoryResponse_CODE_OK,
			SearchStrList: emptyList,
		}, nil
	}

}
