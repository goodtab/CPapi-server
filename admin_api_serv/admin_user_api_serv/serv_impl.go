package admin_user_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/user_api"
)

type UserAdminApiImpl struct {
	user_api.UnimplementedUserAdminApiServer
}

func (apiImpl *UserAdminApiImpl) List(ctx context.Context, req *user_api.AdminListRequest) (*user_api.AdminListResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserAdminApiImpl) Get(ctx context.Context, req *user_api.AdminGetRequest) (*user_api.AdminGetResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserAdminApiImpl) SetState(ctx context.Context, req *user_api.AdminSetStateRequest) (*user_api.AdminSetStateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserAdminApiImpl) Create(ctx context.Context, req *user_api.AdminCreateRequest) (*user_api.AdminCreateResponse, error) {
	//TODO
	return nil, nil
}
