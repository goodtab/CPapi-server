package admin_docker_template_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/docker_template_api"
)

type DockerTemplateAdminImpl struct {
	docker_template_api.UnimplementedDockerTemplateAdminApiServer
}

func (apiImpl *DockerTemplateAdminImpl) CreateCate(ctx context.Context, req *docker_template_api.AdminCreateCateRequest) (*docker_template_api.AdminCreateCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) UpdateCate(ctx context.Context, req *docker_template_api.AdminUpdateCateRequest) (*docker_template_api.AdminUpdateCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) RemoveCate(ctx context.Context, req *docker_template_api.AdminRemoveCateRequest) (*docker_template_api.AdminRemoveCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) CreateApp(ctx context.Context, req *docker_template_api.AdminCreateAppRequest) (*docker_template_api.AdminCreateAppResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) UpdateApp(ctx context.Context, req *docker_template_api.AdminUpdateAppRequest) (*docker_template_api.AdminUpdateAppResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) RemoveApp(ctx context.Context, req *docker_template_api.AdminRemoveAppRequest) (*docker_template_api.AdminRemoveAppResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) CreateTemplate(ctx context.Context, req *docker_template_api.AdminCreateTemplateRequest) (*docker_template_api.AdminCreateTemplateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *DockerTemplateAdminImpl) RemoveTemplate(ctx context.Context, req *docker_template_api.AdminRemoveTemplateRequest) (*docker_template_api.AdminRemoveTemplateResponse, error) {
	//TODO
	return nil, nil
}
