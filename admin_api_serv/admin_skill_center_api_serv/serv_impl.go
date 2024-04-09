package admin_skill_center_api_serv

import "atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"

type SkillCenterAdminApiImpl struct {
	skill_center_api.UnimplementedSkillCenterAdminApiServer
	adminCfgPath string
}

func NewSkillCenterAdminApiImpl(adminCfgPath string) *SkillCenterAdminApiImpl {
	return &SkillCenterAdminApiImpl{adminCfgPath: adminCfgPath}
}
