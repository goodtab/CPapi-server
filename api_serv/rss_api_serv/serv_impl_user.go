package rss_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/rss_dao"
)

func (apiImpl *RssApiImpl) ListCate(ctx context.Context, req *rss_api.ListCateRequest) (*rss_api.ListCateResponse, error) {
	emptyList := []*rss_api.FeedCate{}

	_, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		_, ok = dao.CacheDao.GetSession(ctx, req.SessionId)
		if !ok {
			return &rss_api.ListCateResponse{
				Code:     rss_api.ListCateResponse_CODE_WRONG_SESSION,
				ErrMsg:   "会话不存在",
				CateList: emptyList,
			}, nil
		}
	}

	cateItemList, err := rss_dao.FeedCateDao.List(ctx)
	if err != nil {
		return nil, err
	}

	cateList := []*rss_api.FeedCate{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToFeedCate())
	}
	return &rss_api.ListCateResponse{
		Code:     rss_api.ListCateResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *RssApiImpl) ListFeed(ctx context.Context, req *rss_api.ListFeedRequest) (*rss_api.ListFeedResponse, error) {
	emptyList := []*rss_api.Feed{}

	_, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	userId := ""
	if !ok {
		sess, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
		if !ok {
			return &rss_api.ListFeedResponse{
				Code:     rss_api.ListFeedResponse_CODE_WRONG_SESSION,
				ErrMsg:   "会话不存在",
				FeedList: emptyList,
			}, nil
		}
		userId = sess.UserId
	}

	exist, err := rss_dao.FeedCateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &rss_api.ListFeedResponse{
			Code:     rss_api.ListFeedResponse_CODE_NO_CATE,
			ErrMsg:   "目标分类不存在",
			FeedList: emptyList,
		}, nil
	}

	watchMap := map[string]bool{}
	if userId != "" {
		feedIdList, err := rss_dao.FeedWatchDao.DistinctFeedId(ctx, userId)
		if err != nil {
			return nil, err
		}
		for _, feedId := range feedIdList {
			watchMap[feedId] = true
		}
	}

	count, err := rss_dao.FeedDao.Count(ctx, req.CateId, req.FilterByKeyword, req.Keyword)
	if err != nil {
		return nil, err
	}
	feedItemList, err := rss_dao.FeedDao.List(ctx, req.CateId, req.FilterByKeyword, req.Keyword, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	feedList := []*rss_api.Feed{}
	for _, feedItem := range feedItemList {
		feed := feedItem.ToFeed()
		feed.MyWatch = watchMap[feed.FeedId]
		feedList = append(feedList, feed)
	}
	return &rss_api.ListFeedResponse{
		Code:       rss_api.ListFeedResponse_CODE_OK,
		TotalCount: count,
		FeedList:   feedList,
	}, nil
}

func (apiImpl *RssApiImpl) ListEntry(ctx context.Context, req *rss_api.ListEntryRequest) (*rss_api.ListEntryResponse, error) {
	emptyList := []*rss_api.FeedEntry{}

	_, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		_, ok = dao.CacheDao.GetSession(ctx, req.SessionId)
		if !ok {
			return &rss_api.ListEntryResponse{
				Code:      rss_api.ListEntryResponse_CODE_WRONG_SESSION,
				ErrMsg:    "会话不存在",
				EntryList: emptyList,
			}, nil
		}
	}

	count, err := rss_dao.FeedEntryDao.Count(ctx, req.FeedIdList)
	if err != nil {
		return nil, err
	}
	entryItemList, err := rss_dao.FeedEntryDao.List(ctx, req.FeedIdList, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//获取Feed信息
	feedIdList := []string{}
	for _, entryItem := range entryItemList {
		feedIdList = append(feedIdList, entryItem.FeedId)
	}
	feedItemList, err := rss_dao.FeedDao.ListById(ctx, feedIdList)
	if err != nil {
		return nil, err
	}
	feedNameMap := map[string]string{}
	for _, feedItem := range feedItemList {
		feedNameMap[feedItem.FeedId] = feedItem.FeedName
	}
	//生成结果
	entryList := []*rss_api.FeedEntry{}
	for _, entryItem := range entryItemList {
		entry := entryItem.ToFeedEntry()
		entry.FeedName = feedNameMap[entryItem.FeedId]
		entryList = append(entryList, entry)
	}
	return &rss_api.ListEntryResponse{
		Code:       rss_api.ListEntryResponse_CODE_OK,
		TotalCount: count,
		EntryList:  entryList,
	}, nil
}
