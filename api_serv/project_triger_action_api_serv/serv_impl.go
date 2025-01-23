//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_action_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
)

type ProjectTrigerActionApiImpl struct {
	project_triger_action_api.UnimplementedProjectTrigerActionApiServer
}

func (apiImpl *ProjectTrigerActionApiImpl) Create(ctx context.Context, req *project_triger_action_api.CreateRequest) (*project_triger_action_api.CreateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) List(ctx context.Context, req *project_triger_action_api.ListRequest) (*project_triger_action_api.ListResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) Get(ctx context.Context, req *project_triger_action_api.GetRequest) (*project_triger_action_api.GetResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) Remove(ctx context.Context, req *project_triger_action_api.RemoveRequest) (*project_triger_action_api.RemoveResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateScript(ctx context.Context, req *project_triger_action_api.UpdateScriptRequest) (*project_triger_action_api.UpdateScriptResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdatePerm(ctx context.Context, req *project_triger_action_api.UpdatePermRequest) (*project_triger_action_api.UpdatePermResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateFilter(ctx context.Context, req *project_triger_action_api.UpdateFilterRequest) (*project_triger_action_api.UpdateFilterResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) UpdateExtConfigName(ctx context.Context, req *project_triger_action_api.UpdateExtConfigNameRequest) (*project_triger_action_api.UpdateExtConfigNameResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) GetAgentSecret(ctx context.Context, req *project_triger_action_api.GetAgentSecretRequest) (*project_triger_action_api.GetAgentSecretResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectTrigerActionApiImpl) ResetAgentSecret(ctx context.Context, rq *project_triger_action_api.ResetAgentSecretRequest) (*project_triger_action_api.ResetAgentSecretResponse, error) {
	//TODO
	return nil, nil
}
