package skill_center_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
)

type SkillCenterApiImpl struct {
	skill_center_api.UnimplementedSkillCenterApiServer
}

func (apiImpl *SkillCenterApiImpl) ListSkillCate(ctx context.Context, req *skill_center_api.ListSkillCateRequest) (*skill_center_api.ListSkillCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillCenterApiImpl) GetSkillCate(ctx context.Context, req *skill_center_api.GetSkillCateRequest) (*skill_center_api.GetSkillCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillCenterApiImpl) ListSkillFolder(ctx context.Context, req *skill_center_api.ListSkillFolderRequest) (*skill_center_api.ListSkillFolderResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillCenterApiImpl) GetSkillFolder(ctx context.Context, req *skill_center_api.GetSkillFolderRequest) (*skill_center_api.GetSkillFolderResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillCenterApiImpl) ListSkillPoint(ctx context.Context, req *skill_center_api.ListSkillPointRequest) (*skill_center_api.ListSkillPointResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillCenterApiImpl) GetSkillPoint(ctx context.Context, req *skill_center_api.GetSkillPointRequest) (*skill_center_api.GetSkillPointResponse, error) {
	//TODO
	return nil, nil
}
