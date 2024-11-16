//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_user_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_user_api"
)

type RoadmapUserApiImpl struct {
	roadmap_user_api.UnimplementedRoadmapUserApiServer
}

func (apiImpl *RoadmapUserApiImpl) SetAccess(ctx context.Context, req *roadmap_user_api.SetAccessRequest) (*roadmap_user_api.SetAccessResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *RoadmapUserApiImpl) ListAccess(ctx context.Context, req *roadmap_user_api.ListAccessRequest) (*roadmap_user_api.ListAccessResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *RoadmapUserApiImpl) RemoveAccess(ctx context.Context, req *roadmap_user_api.RemoveAccessRequest) (*roadmap_user_api.RemoveAccessResponse, error) {
	//TODO
	return nil, nil
}
