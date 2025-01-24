//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_triger_action_tpl_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/config"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_tpl_api"
)

type TrigerActionTplAdminApiImpl struct {
	triger_action_tpl_api.UnimplementedTrigerActionTplAdminApiServer
	adminCfg *config.AdminCfg
}

func NewTrigerActionTplAdminApiImpl(adminCfg *config.AdminCfg) *TrigerActionTplAdminApiImpl {
	return &TrigerActionTplAdminApiImpl{adminCfg: adminCfg}
}

func (apiImpl *TrigerActionTplAdminApiImpl) Create(ctx context.Context, req *triger_action_tpl_api.AdminCreateRequest) (*triger_action_tpl_api.AdminCreateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) Remove(ctx context.Context, req *triger_action_tpl_api.AdminRemoveRequest) (*triger_action_tpl_api.AdminRemoveResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateBasic(ctx context.Context, req *triger_action_tpl_api.AdminUpdateBasicRequest) (*triger_action_tpl_api.AdminUpdateBasicResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateFilter(ctx context.Context, req *triger_action_tpl_api.AdminUpdateFilterRequest) (*triger_action_tpl_api.AdminUpdateFilterResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdatePerm(ctx context.Context, req *triger_action_tpl_api.AdminUpdatePermRequest) (*triger_action_tpl_api.AdminUpdatePermResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateScriptContent(ctx context.Context, req *triger_action_tpl_api.AdminUpdateScriptContentRequest) (*triger_action_tpl_api.AdminUpdateScriptContentResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateExtraAttrDefine(ctx context.Context, req *triger_action_tpl_api.AdminUpdateExtraAttrDefineRequest) (*triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse, error) {
	//TODO
	return nil, nil
}
