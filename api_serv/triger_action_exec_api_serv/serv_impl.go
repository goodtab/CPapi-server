//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_action_exec_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
)

type TrigerActionExecApiImpl struct {
	triger_action_exec_api.UnimplementedTrigerActionExecApiServer
}

func (apiIMpl *TrigerActionExecApiImpl) GetAgentSecret(ctx context.Context, req *triger_action_exec_api.GetAgentSecretRequest) (*triger_action_exec_api.GetAgentSecretResponse, error) {
	//TODO
	return nil, nil
}

func (apiIMpl *TrigerActionExecApiImpl) ResetAgentSecret(ctx context.Context, req *triger_action_exec_api.ResetAgentSecretRequest) (*triger_action_exec_api.ResetAgentSecretResponse, error) {
	//TODO
	return nil, nil
}

func (apiIMpl *TrigerActionExecApiImpl) ListAgent(ctx context.Context, req *triger_action_exec_api.ListAgentRequest) (*triger_action_exec_api.ListAgentResponse, error) {
	//TODO
	return nil, nil
}

func (apiIMpl *TrigerActionExecApiImpl) GetAgent(ctx context.Context, req *triger_action_exec_api.GetAgentRequest) (*triger_action_exec_api.GetAgentResponse, error) {
	//TODO
	return nil, nil
}

func (apiIMpl *TrigerActionExecApiImpl) ListExecResult(ctx context.Context, req *triger_action_exec_api.ListExecResultRequest) (*triger_action_exec_api.ListExecResultResponse, error) {
	//TODO
	return nil, nil
}

func (apiIMpl *TrigerActionExecApiImpl) RemoveExecResult(ctx context.Context, req *triger_action_exec_api.RemoveExecResultRequest) (*triger_action_exec_api.RemoveExecResultResponse, error) {
	//TODO
	return nil, nil
}
