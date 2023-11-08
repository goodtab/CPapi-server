package admin_group_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/group_api"
)

type GroupAdminApiImpl struct {
	group_api.UnimplementedGroupAdminApiServer
	adminCfgPath string
}

func NewGroupAdminApiImpl(adminCfgPath string) *GroupAdminApiImpl {
	return &GroupAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *GroupAdminApiImpl) List(ctx context.Context, req *group_api.AdminListRequest) (*group_api.AdminListResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *GroupAdminApiImpl) UpdatePub(ctx context.Context, req *group_api.AdminUpdatePubRequest) (*group_api.AdminUpdatePubResponse, error) {
	//TODO
	return nil, nil
}
