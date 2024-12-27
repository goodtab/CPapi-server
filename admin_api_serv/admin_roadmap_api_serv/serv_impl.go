//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_roadmap_api_serv

import (
	"atomgit.com/openlinksaas-org/api-server/config"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_api"
)

type RoadmapAdminApiImpl struct {
	roadmap_api.UnimplementedRoadmapAdminApiServer
	adminCfg *config.AdminCfg
}

func NewRoadmapAdminApiImpl(adminCfg *config.AdminCfg) *RoadmapAdminApiImpl {
	return &RoadmapAdminApiImpl{adminCfg: adminCfg}
}
