package http_custom_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/http_custom_api"
)

type HttpCustomApiImpl struct {
	http_custom_api.UnimplementedHttpCustomApiServer
}

func (apiImpl *HttpCustomApiImpl) CreateCustom(ctx context.Context, req *http_custom_api.CreateCustomRequest) (*http_custom_api.CreateCustomResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *HttpCustomApiImpl) GetCustom(ctx context.Context, req *http_custom_api.GetCustomRequest) (*http_custom_api.GetCustomResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *HttpCustomApiImpl) UpdateCustom(ctx context.Context, req *http_custom_api.UpdateCustomRequest) (*http_custom_api.UpdateCustomResponse, error) {
	//TODO
	return nil, nil
}
