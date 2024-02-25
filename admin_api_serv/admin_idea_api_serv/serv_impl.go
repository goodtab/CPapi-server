package admin_idea_api_serv

import "atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"

type ProjectIdeaAdminApiImpl struct {
	project_idea_api.UnimplementedProjectIdeaAdminApiServer
	adminCfgPath string
}

func NewProjectIdeaAdminApiImpl(adminCfgPath string) *ProjectIdeaAdminApiImpl {
	return &ProjectIdeaAdminApiImpl{adminCfgPath: adminCfgPath}
}
