package admin_docker_template_api_serv

import (
	"atomgit.com/openlinksaas/proto-gen-go.git/docker_template_api"
)

type DockerTemplateAdminImpl struct {
	docker_template_api.UnimplementedDockerTemplateAdminApiServer
	adminCfgPath string
}

func NewDockerTemplateAdminImpl(adminCfgPath string) *DockerTemplateAdminImpl {
	return &DockerTemplateAdminImpl{adminCfgPath: adminCfgPath}
}
