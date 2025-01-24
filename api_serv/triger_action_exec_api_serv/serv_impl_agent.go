//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_exec_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
)

type TrigerActionExecAgentApiImpl struct {
	triger_action_exec_api.UnimplementedTrigerActionExecAgentApiServer
}

func (apiImpl *TrigerActionExecAgentApiImpl) GetTime(ctx context.Context, req *triger_action_exec_api.AgentGetTimeRequest) (*triger_action_exec_api.AgentGetTimeResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) WaitExec(ctx context.Context, req *triger_action_exec_api.AgentWaitExecRequest) (*triger_action_exec_api.AgentWaitExecResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *TrigerActionExecAgentApiImpl) ReportResult(ctx context.Context, req *triger_action_exec_api.AgentReportResultRequest) (*triger_action_exec_api.AgentReportResultResponse, error) {
	//TODO
	return nil, nil
}
