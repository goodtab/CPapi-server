package admin_org_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/org_api"
)

type OrgAdminApiImpl struct {
	org_api.UnimplementedOrgAdminApiServer
}

func (apiImpl *OrgAdminApiImpl) CreateDepartMent(ctx context.Context, req *org_api.AdminCreateDepartMentRequest) (*org_api.AdminCreateDepartMentResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgAdminApiImpl) UpdateDepartMent(ctx context.Context, req *org_api.AdminUpdateDepartMentRequest) (*org_api.AdminUpdateDepartMentResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgAdminApiImpl) ListDepartMent(ctx context.Context, req *org_api.AdminListDepartMentRequest) (*org_api.AdminListDepartMentResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgAdminApiImpl) RemoveDepartMent(ctx context.Context, req *org_api.AdminRemoveDepartMentRequest) (*org_api.AdminRemoveDepartMentResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgAdminApiImpl) AddDepartMentUser(ctx context.Context, req *org_api.AdminAddDepartMentUserRequest) (*org_api.AdminAddDepartMentUserResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgAdminApiImpl) RemoveDepartMentUser(ctx context.Context, req *org_api.AdminRemoveDepartMentUserRequest) (*org_api.AdminRemoveDepartMentUserResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgAdminApiImpl) ListDepartMentUser(ctx context.Context, req *org_api.AdminListDepartMentUserRequest) (*org_api.AdminListDepartMentUserResponse, error) {
	//TODO
	return nil, nil
}
