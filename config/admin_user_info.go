package config

import (
	"os"

	"gopkg.in/yaml.v2"
	"jihulab.com/linksaas/proto-gen-go/admin_auth_api"
)

type OrgPermConfig struct {
	Read       bool `yaml:"read"`
	Create     bool `yaml:"create"`
	Update     bool `yaml:"update"`
	Move       bool `yaml:"move"`
	Remove     bool `yaml:"remove"`
	AddUser    bool `yaml:"addUser"`
	RemoveUser bool `yaml:"removeUser"`
}

type UserPermConfig struct {
	Read          bool `yaml:"read"`
	Create        bool `yaml:"create"`
	SetState      bool `yaml:"setState"`
	ResetPassword bool `yaml:"resetPassword"`
}

type ProjectPermConfig struct {
	Read   bool `yaml:"read"`
	Create bool `yaml:"create"`
	Update bool `yaml:"update"`
}

type ProjectMemberConfig struct {
	Read   bool `yaml:"read"`
	Add    bool `yaml:"add"`
	Remove bool `yaml:"remove"`
}

type AdminPermConfig struct {
	Org           OrgPermConfig       `yaml:"org"`
	User          UserPermConfig      `yaml:"user"`
	Project       ProjectPermConfig   `yaml:"project"`
	ProjectMember ProjectMemberConfig `yaml:"projectMember"`
}

func (perm *AdminPermConfig) ToAdminPermInfo() *admin_auth_api.AdminPermInfo {
	return &admin_auth_api.AdminPermInfo{
		OrgPerm: &admin_auth_api.OrgPerm{
			Read:       perm.Org.Read,
			Create:     perm.Org.Create,
			Update:     perm.Org.Update,
			Move:       perm.Org.Move,
			Remove:     perm.Org.Remove,
			AddUser:    perm.Org.AddUser,
			RemoveUser: perm.Org.RemoveUser,
		},
		UserPerm: &admin_auth_api.UserPerm{
			Read:          perm.User.Read,
			Create:        perm.User.Create,
			SetState:      perm.User.SetState,
			ResetPassword: perm.User.ResetPassword,
		},
		ProjectPerm: &admin_auth_api.ProjectPerm{
			Read:   perm.Project.Read,
			Create: perm.Project.Create,
			Update: perm.Project.Update,
		},
		ProjectMemberPerm: &admin_auth_api.ProjectMemberPerm{
			Read:   perm.ProjectMember.Read,
			Add:    perm.ProjectMember.Add,
			Remove: perm.ProjectMember.Remove,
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
