package project_cicd_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
)

type ProjectCiCdApiImpl struct {
	project_cicd_api.UnimplementedProjectCiCdApiServer
}

func (apiImpl *ProjectCiCdApiImpl) ListAgent(ctx context.Context, req *project_cicd_api.ListAgentRequest) (*project_cicd_api.ListAgentResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectCiCdApiImpl) ListExecResult(ctx context.Context, req *project_cicd_api.ListExecResultRequest) (*project_cicd_api.ListExecResultResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectCiCdApiImpl) CalcReqSign(ctx context.Context, req *project_cicd_api.CalcReqSignRequest) (*project_cicd_api.CalcReqSignResponse, error) {
	//TODO
	return nil, nil
}
