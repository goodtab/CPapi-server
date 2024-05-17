//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"os"

	"atomgit.com/openlinksaas/proto-gen-go.git/admin_auth_api"
	"gopkg.in/yaml.v2"
)

type UserPermConfig struct {
	Read           bool `yaml:"read"`
	Create         bool `yaml:"create"`
	SetState       bool `yaml:"setState"`
	SetTestAccount bool `yaml:"setTestAccount"`
	ResetPassword  bool `yaml:"resetPassword"`
	AccessEvent    bool `yaml:"accessEvent"`
}

type ProjectPermConfig struct {
	Read        bool `yaml:"read"`
	Update      bool `yaml:"update"`
	AccessEvent bool `yaml:"accessEvent"`
}

type ProjectMemberConfig struct {
	Read bool `yaml:"read"`
}

type MenuConfig struct {
	Read   bool `yaml:"read"`
	Add    bool `yaml:"add"`
	Remove bool `yaml:"remove"`
	Update bool `yaml:"update"`
}

type AppStoreConfig struct {
	Read          bool `yaml:"read"`
	AddCate       bool `yaml:"addCate"`
	UpdateCate    bool `yaml:"updateCate"`
	RemoveCate    bool `yaml:"removeCate"`
	AddApp        bool `yaml:"addApp"`
	UpdateApp     bool `yaml:"updateApp"`
	RemoveApp     bool `yaml:"removeApp"`
	RemoveComment bool `yaml:"removeComment"`
}

type DockerTemplateConfig struct {
	Read           bool `yaml:"read"`
	CreateCate     bool `yaml:"createCate"`
	UpdateCate     bool `yaml:"updateCate"`
	RemoveCate     bool `yaml:"removeCate"`
	CreateApp      bool `yaml:"createApp"`
	UpdateApp      bool `yaml:"updateApp"`
	RemoveApp      bool `yaml:"removeApp"`
	CreateTemplate bool `yaml:"createTemplate"`
	RemoveTemplate bool `yaml:"removeTemplate"`
	RemoveComment  bool `yaml:"removeComment"`
}

type DevContainerConfig struct {
	Read                 bool `yaml:"read"`
	AddPackage           bool `yaml:"addPackage"`
	RemovePackage        bool `yaml:"removePackage"`
	AddPackageVersion    bool `yaml:"addPackageVersion"`
	RemovePackageVersion bool `yaml:"removePackageVersion"`
}

type IdeaStoreConfig struct {
	Read            bool `yaml:"read"`
	CreateStoreCate bool `yaml:"createStoreCate"`
	UpdateStoreCate bool `yaml:"updateStoreCate"`
	RemoveStoreCate bool `yaml:"removeStoreCate"`
	CreateStore     bool `yaml:"createStore"`
	UpdateStore     bool `yaml:"updateStore"`
	MoveStore       bool `yaml:"moveStore"`
	RemoveStore     bool `yaml:"removeStore"`
	CreateIdea      bool `yaml:"createIdea"`
	UpdateIdea      bool `yaml:"updateIdea"`
	MoveIdea        bool `yaml:"moveIdea"`
	RemoveIdea      bool `yaml:"removeIdea"`
}

type WidgetStoreConfig struct {
	Read         bool `yaml:"read"`
	AddWidget    bool `yaml:"addWidget"`
	UpdateWidget bool `yaml:"updateWidget"`
	RemoveWidget bool `yaml:"removeWidget"`
}

type SwStoreConfig struct {
	Read           bool `yaml:"read"`
	AddCate        bool `yaml:"addCate"`
	UpdateCate     bool `yaml:"updateCate"`
	RemoveCate     bool `yaml:"removeCate"`
	AddSoftWare    bool `yaml:"addSoftWare"`
	UpdateSoftWare bool `yaml:"updateSoftWare"`
	RemoveSoftWare bool `yaml:"removeSoftWare"`
}

type SkillCenterConfig struct {
	Read           bool `yaml:"read"`
	CreateCate     bool `yaml:"createCate"`
	UpdateCate     bool `yaml:"updateCate"`
	RemoveCate     bool `yaml:"removeCate"`
	CreateFolder   bool `yaml:"createFolder"`
	UpdateFolder   bool `yaml:"updateFolder"`
	RemoveFolder   bool `yaml:"removeFolder"`
	MoveFolder     bool `yaml:"moveFolder"`
	CreatePoint    bool `yaml:"createPoint"`
	UpdatePoint    bool `yaml:"updatePoint"`
	RemovePoint    bool `yaml:"removePoint"`
	MovePoint      bool `yaml:"movePoint"`
	AddResource    bool `yaml:"addResource"`
	UpdateResource bool `yaml:"updateResource"`
	RemoveResource bool `yaml:"removeResource"`
	AddQuestion    bool `yaml:"addQuestion"`
	UpdateQuestion bool `yaml:"updateQuestion"`
	RemoveQuestion bool `yaml:"removeQuestion"`
}

type OrgConfig struct {
	Read   bool `yaml:"read"`
	Update bool `yaml:"update"`
}

type OrgMemberConfig struct {
	Read bool `yaml:"read"`
}

type KeywordConfig struct {
	Read   bool `yaml:"read"`
	Add    bool `yaml:"add"`
	Remove bool `yaml:"remove"`
}

type AdminPermConfig struct {
	User           UserPermConfig       `yaml:"user"`
	Project        ProjectPermConfig    `yaml:"project"`
	ProjectMember  ProjectMemberConfig  `yaml:"projectMember"`
	Menu           MenuConfig           `yaml:"menu"`
	AppStore       AppStoreConfig       `yaml:"appstore"`
	DockerTemplate DockerTemplateConfig `yaml:"dockerTemplate"`
	DevContainer   DevContainerConfig   `yaml:"devContainer"`
	IdeaStore      IdeaStoreConfig      `yaml:"ideaStore"`
	WidgetStore    WidgetStoreConfig    `yaml:"widgetStore"`
	SwStore        SwStoreConfig        `yaml:"swStore"`
	SkillCenter    SkillCenterConfig    `yaml:"skillCenter"`
	Org            OrgConfig            `yaml:"org"`
	OrgMember      OrgMemberConfig      `yaml:"orgMember"`
	Keyword        KeywordConfig        `yaml:"keyword"`
}

func (perm *AdminPermConfig) ToAdminPermInfo(globalServer bool) *admin_auth_api.AdminPermInfo {
	return &admin_auth_api.AdminPermInfo{
		GlobalServer: globalServer,
		UserPerm: &admin_auth_api.UserPerm{
			Read:           perm.User.Read,
			Create:         perm.User.Create,
			SetState:       perm.User.SetState,
			ResetPassword:  perm.User.ResetPassword,
			AccessEvent:    perm.User.AccessEvent,
			SetTestAccount: perm.User.SetTestAccount,
		},
		ProjectPerm: &admin_auth_api.ProjectPerm{
			Read:        perm.Project.Read,
			Update:      perm.Project.Update,
			AccessEvent: perm.Project.AccessEvent,
		},
		ProjectMemberPerm: &admin_auth_api.ProjectMemberPerm{
			Read: perm.ProjectMember.Read,
		},
		MenuPerm: &admin_auth_api.MenuPerm{
			Read:   perm.Menu.Read,
			Add:    perm.Menu.Add,
			Remove: perm.Menu.Remove,
			Update: perm.Menu.Update,
		},
		AppStorePerm: &admin_auth_api.AppStorePerm{
			Read:          perm.AppStore.Read,
			AddCate:       perm.AppStore.AddCate,
			UpdateCate:    perm.AppStore.UpdateCate,
			RemoveCate:    perm.AppStore.RemoveCate,
			AddApp:        perm.AppStore.AddApp,
			UpdateApp:     perm.AppStore.UpdateApp,
			RemoveApp:     perm.AppStore.RemoveApp,
			RemoveComment: perm.AppStore.RemoveComment,
		},
		DockerTemplatePerm: &admin_auth_api.DockerTemplatePerm{
			Read:           perm.DockerTemplate.Read,
			CreateCate:     perm.DockerTemplate.CreateCate,
			UpdateCate:     perm.DockerTemplate.UpdateCate,
			RemoveCate:     perm.DockerTemplate.RemoveCate,
			CreateApp:      perm.DockerTemplate.CreateApp,
			UpdateApp:      perm.DockerTemplate.UpdateApp,
			RemoveApp:      perm.DockerTemplate.RemoveApp,
			CreateTemplate: perm.DockerTemplate.CreateTemplate,
			RemoveTemplate: perm.DockerTemplate.RemoveTemplate,
			RemoveComment:  perm.DockerTemplate.RemoveComment,
		},
		DevContainerPerm: &admin_auth_api.DevContainerPerm{
			Read:                 perm.DevContainer.Read,
			AddPackage:           perm.DevContainer.AddPackage,
			RemovePackage:        perm.DevContainer.RemovePackage,
			AddPackageVersion:    perm.DevContainer.AddPackageVersion,
			RemovePackageVersion: perm.DevContainer.RemovePackageVersion,
		},
		IdeaStorePerm: &admin_auth_api.IdeaStorePerm{
			Read:            perm.IdeaStore.Read,
			CreateStoreCate: perm.IdeaStore.CreateStoreCate,
			UpdateStoreCate: perm.IdeaStore.UpdateStoreCate,
			RemoveStoreCate: perm.IdeaStore.RemoveStoreCate,
			CreateStore:     perm.IdeaStore.CreateStore,
			UpdateStore:     perm.IdeaStore.UpdateStore,
			MoveStore:       perm.IdeaStore.MoveStore,
			RemoveStore:     perm.IdeaStore.RemoveStore,
			CreateIdea:      perm.IdeaStore.CreateIdea,
			UpdateIdea:      perm.IdeaStore.UpdateIdea,
			MoveIdea:        perm.IdeaStore.MoveIdea,
			RemoveIdea:      perm.IdeaStore.RemoveIdea,
		},
		WidgetStorePerm: &admin_auth_api.WidgetStorePerm{
			Read:         perm.WidgetStore.Read,
			AddWidget:    perm.WidgetStore.AddWidget,
			UpdateWidget: perm.WidgetStore.UpdateWidget,
			RemoveWidget: perm.WidgetStore.RemoveWidget,
		},
		SwStorePerm: &admin_auth_api.SwStorePerm{
			Read:           perm.SwStore.Read,
			AddCate:        perm.SwStore.AddCate,
			UpdateCate:     perm.SwStore.UpdateCate,
			RemoveCate:     perm.SwStore.RemoveCate,
			AddSoftWare:    perm.SwStore.AddSoftWare,
			UpdateSoftWare: perm.SwStore.UpdateSoftWare,
			RemoveSoftWare: perm.SwStore.RemoveSoftWare,
		},
		SkillCenterPerm: &admin_auth_api.SkillCenterPerm{
			Read:           perm.SkillCenter.Read,
			CreateCate:     perm.SkillCenter.CreateCate,
			UpdateCate:     perm.SkillCenter.UpdateCate,
			RemoveCate:     perm.SkillCenter.RemoveCate,
			CreateFolder:   perm.SkillCenter.CreateFolder,
			UpdateFolder:   perm.SkillCenter.UpdateFolder,
			RemoveFolder:   perm.SkillCenter.RemoveFolder,
			MoveFolder:     perm.SkillCenter.MoveFolder,
			CreatePoint:    perm.SkillCenter.CreatePoint,
			UpdatePoint:    perm.SkillCenter.UpdatePoint,
			RemovePoint:    perm.SkillCenter.RemovePoint,
			MovePoint:      perm.SkillCenter.MovePoint,
			AddResource:    perm.SkillCenter.AddResource,
			UpdateResource: perm.SkillCenter.UpdateResource,
			RemoveResource: perm.SkillCenter.RemoveResource,
			AddQuestion:    perm.SkillCenter.AddQuestion,
			UpdateQuestion: perm.SkillCenter.UpdateQuestion,
			RemoveQuestion: perm.SkillCenter.RemoveQuestion,
		},
		OrgPerm: &admin_auth_api.OrgPerm{
			Read:   perm.Org.Read,
			Update: perm.Org.Update,
		},
		OrgMemberPerm: &admin_auth_api.OrgMemberPerm{
			Read: perm.OrgMember.Read,
		},
		KeywordPerm: &admin_auth_api.KeywordPerm{
			Read:   perm.Keyword.Read,
			Add:    perm.Keyword.Add,
			Remove: perm.Keyword.Remove,
		},
	}
}

type AdminUserConfig struct {
	UserName string          `yaml:"userName"`
	PubKey   string          `yaml:"pubKey"`
	Perm     AdminPermConfig `yaml:"perm"`
}

func LoadAdminUserConfig(fileName string) ([]*AdminUserConfig, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}
	retList := []*AdminUserConfig{}
	err = yaml.Unmarshal(data, &retList)
	return retList, err
}
