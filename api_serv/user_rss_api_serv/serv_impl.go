package user_rss_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/user_rss_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/rss_dao"
)

type UserRssApiImpl struct {
	user_rss_api.UnimplementedUserRssApiServer
}

func (apiImpl *UserRssApiImpl) Watch(ctx context.Context, req *user_rss_api.WatchRequest) (*user_rss_api.WatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_rss_api.WatchResponse{
			Code:   user_rss_api.WatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	exist, err := rss_dao.FeedWatchDao.Exist(ctx, sessionItem.UserId, req.FeedId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &user_rss_api.WatchResponse{
			Code: user_rss_api.WatchResponse_CODE_OK,
		}, nil
	}

	exist, err = rss_dao.FeedDao.Exist(ctx, req.FeedId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_rss_api.WatchResponse{
			Code:   user_rss_api.WatchResponse_CODE_NO_FEED,
			ErrMsg: "目标不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = rss_dao.FeedWatchDao.Insert(sessCtx, &rss_dao.FeedWatchDbItem{
			UserId: sessionItem.UserId,
			FeedId: req.FeedId,
		})
		if err != nil {
			return nil, err
		}
		err = rss_dao.FeedDao.IncWatchCount(sessCtx, req.FeedId)
		if err != nil {
			return nil, err
		}
		return &user_rss_api.WatchResponse{
			Code: user_rss_api.WatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_rss_api.WatchResponse), nil
}

func (apiImpl *UserRssApiImpl) Unwatch(ctx context.Context, req *user_rss_api.UnwatchRequest) (*user_rss_api.UnwatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_rss_api.UnwatchResponse{
			Code:   user_rss_api.UnwatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	exist, err := rss_dao.FeedWatchDao.Exist(ctx, sessionItem.UserId, req.FeedId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_rss_api.UnwatchResponse{
			Code: user_rss_api.UnwatchResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		hasRemove, err := rss_dao.FeedWatchDao.Remove(sessCtx, sessionItem.UserId, req.FeedId)
		if err != nil {
			return nil, err
		}
		if hasRemove {
			err = rss_dao.FeedDao.DecWatchCount(sessCtx, req.FeedId)
			if err != nil {
				return nil, err
			}
		}
		return &user_rss_api.UnwatchResponse{
			Code: user_rss_api.UnwatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_rss_api.UnwatchResponse), nil
}

func (apiImpl *UserRssApiImpl) ListFeed(ctx context.Context, req *user_rss_api.ListFeedRequest) (*user_rss_api.ListFeedResponse, error) {
	emptyList := []*user_rss_api.Feed{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_rss_api.ListFeedResponse{
			Code:     user_rss_api.ListFeedResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			FeedList: emptyList,
		}, nil
	}

	feedIdList, err := rss_dao.FeedWatchDao.DistinctFeedId(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	feedItemList, err := rss_dao.FeedDao.ListById(ctx, feedIdList)
	if err != nil {
		return nil, err
	}
	//补充cate
	cateItemList, err := rss_dao.FeedCateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	cateNameMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}

	//生产结构
	feedList := []*user_rss_api.Feed{}
	for _, feedItem := range feedItemList {
		feed := feedItem.ToUserFeed()
		feed.CateName = cateNameMap[feedItem.FeedId]
		feedList = append(feedList, feed)
	}

	return &user_rss_api.ListFeedResponse{
		Code:     user_rss_api.ListFeedResponse_CODE_OK,
		FeedList: feedList,
	}, nil
}
