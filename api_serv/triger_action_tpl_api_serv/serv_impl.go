//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_tpl_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_tpl_api"
)

type TrigerActionTplApiImpl struct {
	triger_action_tpl_api.UnimplementedTrigerActionTplApiServer
}

func (apiImpl *TrigerActionTplApiImpl) List(ctx context.Context, req *triger_action_tpl_api.ListRequest) (*triger_action_tpl_api.ListResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionTplApiImpl) Get(ctx context.Context, req *triger_action_tpl_api.GetRequst) (*triger_action_tpl_api.GetResponse, error) {
	//TODO
	return nil, nil
}
