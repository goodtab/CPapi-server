package testcase_dao

import "atomgit.com/openlinksaas/proto-gen-go.git/project_testcase_api"

type PermSettingDbItem struct {
	UpdateForAll          bool     `bson:"updateForAll"`
	ExtraUpdateUserIdList []string `bson:"extraUpdateUserIdList"`
}

func (item *PermSettingDbItem) ToPermSetting() *project_testcase_api.PermSetting {
	return &project_testcase_api.PermSetting{
		UpdateForAll:          item.UpdateForAll,
		ExtraUpdateUserIdList: item.ExtraUpdateUserIdList,
	}
}
