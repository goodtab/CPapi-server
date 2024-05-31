//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_test_api_serv

import (
	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_test_api"
)

type SkillTestAdminApiImpl struct {
	skill_test_api.UnimplementedSkillTestAdminApiServer
	adminCfg *config.AdminCfg
}

func NewSkillTestAdminApiImpl(adminCfg *config.AdminCfg) *SkillTestAdminApiImpl {
	return &SkillTestAdminApiImpl{adminCfg: adminCfg}
}
