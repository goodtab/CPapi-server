//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_test_api_serv

import "atomgit.com/openlinksaas/proto-gen-go.git/skill_test_api"

type SkillTestAdminApiImpl struct {
	skill_test_api.UnimplementedSkillTestAdminApiServer
	adminCfgPath string
}

func NewSkillTestAdminApiImpl(adminCfgPath string) *SkillTestAdminApiImpl {
	return &SkillTestAdminApiImpl{adminCfgPath: adminCfgPath}
}
