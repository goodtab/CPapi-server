//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_exec_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
)

type TrigerActionExecAgentApiImpl struct {
	triger_action_exec_api.UnimplementedTrigerActionExecAgentApiServer
}

func (apiImpl *TrigerActionExecAgentApiImpl) GetTime(ctx context.Context, req *triger_action_exec_api.AgentGetTimeRequest) (*triger_action_exec_api.AgentGetTimeResponse, error) {
	nowTime := time.Now().UnixMilli()
	return &triger_action_exec_api.AgentGetTimeResponse{
		TimeStamp: nowTime,
	}, nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) WaitExec(ctx context.Context, req *triger_action_exec_api.AgentWaitExecRequest) (*triger_action_exec_api.AgentWaitExecResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) BeginExec(ctx context.Context, req *triger_action_exec_api.AgentBeginExecRequest) (*triger_action_exec_api.AgentBeginExecResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) EndExec(ctx context.Context, req *triger_action_exec_api.AgentEndExecRequest) (*triger_action_exec_api.AgentEndExecResponse, error) {
	//TODO
	return nil, nil
}
