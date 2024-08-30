//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_docker_template_api_serv

import (
	"atomgit.com/openlinksaas-org/api-server/config"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/docker_template_api"
)

type DockerTemplateAdminImpl struct {
	docker_template_api.UnimplementedDockerTemplateAdminApiServer
	adminCfg *config.AdminCfg
}

func NewDockerTemplateAdminImpl(adminCfg *config.AdminCfg) *DockerTemplateAdminImpl {
	return &DockerTemplateAdminImpl{adminCfg: adminCfg}
}
