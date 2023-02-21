package appstore_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/appstore_api"
)

type AppstoreApiImpl struct {
	appstore_api.UnimplementedAppstoreApiServer
}

func (apiImpl *AppstoreApiImpl) ListMajorCate(ctx context.Context, req *appstore_api.ListMajorCateRequest) (*appstore_api.ListMajorCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *AppstoreApiImpl) ListMinorCate(ctx context.Context, req *appstore_api.ListMinorCateRequest) (*appstore_api.ListMinorCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *AppstoreApiImpl) ListSubMinorCate(ctx context.Context, req *appstore_api.ListSubMinorCateRequest) (*appstore_api.ListSubMinorCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *AppstoreApiImpl) ListApp(ctx context.Context, req *appstore_api.ListAppRequest) (*appstore_api.ListAppResponse, error) {
	//TODO
	return nil, nil
}
