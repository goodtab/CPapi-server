package admin_group_post_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/group_post_api"
)

type GroupPostAdminApiImpl struct {
	group_post_api.UnimplementedGroupPostAdminApiServer
}

func (apiImpl *GroupPostAdminApiImpl) ListAudit(ctx context.Context, req *group_post_api.AdminListAuditRequest) (*group_post_api.AdminListAuditResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *GroupPostAdminApiImpl) AgreeRecommend(ctx context.Context, req *group_post_api.AdminAgreeRecommendRequest) (*group_post_api.AdminAgreeRecommendResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *GroupPostAdminApiImpl) RefuseRecommend(ctx context.Context, req *group_post_api.AdminRefuseRecommendRequest) (*group_post_api.AdminRefuseRecommendResponse, error) {
	//TODO
	return nil, nil
}
