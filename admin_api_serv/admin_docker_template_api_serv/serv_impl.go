//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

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
