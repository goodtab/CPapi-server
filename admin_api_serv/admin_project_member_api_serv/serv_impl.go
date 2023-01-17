package admin_project_member_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/project_member_api"
)

type ProjectMemberAdminApiImpl struct {
	project_member_api.UnimplementedProjectMemberAdminApiServer
}

func (apiImpl *ProjectMemberAdminApiImpl) List(ctx context.Context, req *project_member_api.AdminListRequest) (*project_member_api.AdminListResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectMemberAdminApiImpl) Add(ctx context.Context, req *project_member_api.AdminAddRequest) (*project_member_api.AdminAddResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectMemberAdminApiImpl) Remove(ctx context.Context, req *project_member_api.AdminRemoveRequest) (*project_member_api.AdminRemoveResponse, error) {
	//TODO
	return nil, nil
}
