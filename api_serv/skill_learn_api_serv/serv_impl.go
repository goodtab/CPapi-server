package skill_learn_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/proto-gen-go.git/skill_learn_api"
)

type SkillLearnApiImpl struct {
	skill_learn_api.UnimplementedSkillLearnApiServer
}

func (apiImpl *SkillLearnApiImpl) AddLearnRecord(ctx context.Context, req *skill_learn_api.AddLearnRecordRequest) (*skill_learn_api.AddLearnRecordResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillLearnApiImpl) UpdateLearnRecord(ctx context.Context, req *skill_learn_api.UpdateLearnRecordRequest) (*skill_learn_api.UpdateLearnRecordResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillLearnApiImpl) RemoveLearnRecord(ctx context.Context, req *skill_learn_api.RemoveLearnRecordRequest) (*skill_learn_api.RemoveLearnRecordResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillLearnApiImpl) ListLearnRecord(ctx context.Context, req *skill_learn_api.ListLearnRecordRequest) (*skill_learn_api.ListLearnRecordResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillLearnApiImpl) GetMySkillState(ctx context.Context, req *skill_learn_api.GetMySkillStateRequest) (*skill_learn_api.GetMySkillStateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SkillLearnApiImpl) ListMyLearnRecord(ctx context.Context, req *skill_learn_api.ListMyLearnRecordRequest) (*skill_learn_api.ListMyLearnRecordResponse, error) {
	//TODO
	return nil, nil
}
