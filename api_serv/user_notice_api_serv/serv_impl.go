package user_notice_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/proto-gen-go.git/user_notice_api"
)

type UserNoticeApiImpl struct {
	user_notice_api.UnimplementedUserNoticeApiServer
}

func (apiImpl *UserNoticeApiImpl) GetStatus(ctx context.Context, req *user_notice_api.GetStatusRequest) (*user_notice_api.GetStatusResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserNoticeApiImpl) ListNotice(ctx context.Context, req *user_notice_api.ListNoticeRequest) (*user_notice_api.ListNoticeResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserNoticeApiImpl) GetNotice(ctx context.Context, req *user_notice_api.GetNoticeRequest) (*user_notice_api.GetNoticeResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserNoticeApiImpl) RemoveNotice(ctx context.Context, req *user_notice_api.RemoveNoticeRequest) (*user_notice_api.RemoveNoticeResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserNoticeApiImpl) MarkHasRead(ctx context.Context, req *user_notice_api.MarkHasReadRequest) (*user_notice_api.MarkHasReadResponse, error) {
	//TODO
	return nil, nil
}
