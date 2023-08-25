package user_rss_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/user_rss_api"
)

type UserRssApiImpl struct {
	user_rss_api.UnimplementedUserRssApiServer
}

func (apiImpl *UserRssApiImpl) Watch(ctx context.Context, req *user_rss_api.WatchRequest) (*user_rss_api.WatchResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserRssApiImpl) Unwatch(ctx context.Context, req *user_rss_api.UnwatchRequest) (*user_rss_api.UnwatchResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserRssApiImpl) ListFeed(ctx context.Context, req *user_rss_api.ListFeedRequest) (*user_rss_api.ListFeedResponse, error) {
	//TODO
	return nil, nil
}
