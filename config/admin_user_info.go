package config

import (
	"os"

	"atomgit.com/openlinksaas/proto-gen-go.git/admin_auth_api"
	"gopkg.in/yaml.v2"
)

type UserPermConfig struct {
	Read          bool `yaml:"read"`
	Create        bool `yaml:"create"`
	SetState      bool `yaml:"setState"`
	ResetPassword bool `yaml:"resetPassword"`
	AccessEvent   bool `yaml:"accessEvent"`
}

type ProjectPermConfig struct {
	Read        bool `yaml:"read"`
	Create      bool `yaml:"create"`
	Update      bool `yaml:"update"`
	AccessEvent bool `yaml:"accessEvent"`
}

type ProjectMemberConfig struct {
	Read   bool `yaml:"read"`
	Add    bool `yaml:"add"`
	Remove bool `yaml:"remove"`
}

type MenuConfig struct {
	Read      bool `yaml:"read"`
	Add       bool `yaml:"add"`
	Remove    bool `yaml:"remove"`
	SetWeight bool `yaml:"setWeight"`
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

type PubSearchPermConfig struct {
	Read       bool `yaml:"read"`
	AddCate    bool `yaml:"addCate"`
	UpdateCate bool `yaml:"updateCate"`
	RemoveCate bool `yaml:"removeCate"`
	AddSite    bool `yaml:"addSite"`
	UpdateSite bool `yaml:"updateSite"`
	RemoveSite bool `yaml:"removeSite"`
}

type GroupConfig struct {
	Read           bool `yaml:"read"`
	UpdateGroup    bool `yaml:"updateGroup"`
	AuditRecommend bool `yaml:"auditRecommend"`
}

type DevContainerConfig struct {
	Read                 bool `yaml:"read"`
	AddPackage           bool `yaml:"addPackage"`
	RemovePackage        bool `yaml:"removePackage"`
	AddPackageVersion    bool `yaml:"addPackageVersion"`
	RemovePackageVersion bool `yaml:"removePackageVersion"`
}

type AdminPermConfig struct {
	User           UserPermConfig       `yaml:"user"`
	Project        ProjectPermConfig    `yaml:"project"`
	ProjectMember  ProjectMemberConfig  `yaml:"projectMember"`
	Menu           MenuConfig           `yaml:"menu"`
	AppStore       AppStoreConfig       `yaml:"appstore"`
	DockerTemplate DockerTemplateConfig `yaml:"dockerTemplate"`
	PubSearch      PubSearchPermConfig  `yaml:"pubSearch"`
	Group          GroupConfig          `yaml:"group"`
	DevContainer   DevContainerConfig   `yaml:"devContainer"`
}

func (perm *AdminPermConfig) ToAdminPermInfo() *admin_auth_api.AdminPermInfo {
	return &admin_auth_api.AdminPermInfo{
		UserPerm: &admin_auth_api.UserPerm{
			Read:          perm.User.Read,
			Create:        perm.User.Create,
			SetState:      perm.User.SetState,
			ResetPassword: perm.User.ResetPassword,
			AccessEvent:   perm.User.AccessEvent,
		},
		ProjectPerm: &admin_auth_api.ProjectPerm{
			Read:        perm.Project.Read,
			Create:      perm.Project.Create,
			Update:      perm.Project.Update,
			AccessEvent: perm.Project.AccessEvent,
		},
		ProjectMemberPerm: &admin_auth_api.ProjectMemberPerm{
			Read:   perm.ProjectMember.Read,
			Add:    perm.ProjectMember.Add,
			Remove: perm.ProjectMember.Remove,
		},
		MenuPerm: &admin_auth_api.MenuPerm{
			Read:      perm.Menu.Read,
			Add:       perm.Menu.Add,
			Remove:    perm.Menu.Remove,
			SetWeight: perm.Menu.SetWeight,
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
		PubSearchPerm: &admin_auth_api.PubSearchPerm{
			Read:       perm.PubSearch.Read,
			AddCate:    perm.PubSearch.AddCate,
			UpdateCate: perm.PubSearch.UpdateCate,
			RemoveCate: perm.PubSearch.RemoveCate,
			AddSite:    perm.PubSearch.AddSite,
			UpdateSite: perm.PubSearch.UpdateSite,
			RemoveSite: perm.PubSearch.RemoveSite,
		},
		GroupPerm: &admin_auth_api.GroupPerm{
			Read:           perm.Group.Read,
			UpdateGroup:    perm.Group.UpdateGroup,
			AuditRecommend: perm.Group.AuditRecommend,
		},
		DevContainerPerm: &admin_auth_api.DevContainerPerm{
			Read:                 perm.DevContainer.Read,
			AddPackage:           perm.DevContainer.AddPackage,
			RemovePackage:        perm.DevContainer.RemovePackage,
			AddPackageVersion:    perm.DevContainer.AddPackageVersion,
			RemovePackageVersion: perm.DevContainer.RemovePackageVersion,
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
