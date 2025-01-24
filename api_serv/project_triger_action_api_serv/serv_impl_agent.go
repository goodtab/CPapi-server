//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_action_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
)

type ProjectTrigerActionAgentApiImpl struct {
	project_triger_action_api.UnimplementedProjectTrigerActionAgentApiServer
}

func (apiImpl *ProjectTrigerActionAgentApiImpl) Get(ctx context.Context, req *project_triger_action_api.AgentGetRequest) (*project_triger_action_api.AgentGetResponse, error) {
	//TODO
	return nil, nil
}
