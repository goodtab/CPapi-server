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

type AdConfig struct {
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

type BookStoreConfig struct {
	Read       bool `yaml:"read"`
	AddCate    bool `yaml:"addCate"`
	UpdateCate bool `yaml:"updateCate"`
	RemoveCate bool `yaml:"removeCate"`
	AddBook    bool `yaml:"addBook"`
	UpdateBook bool `yaml:"updateBook"`
	RemoveBook bool `yaml:"removeBook"`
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

type RssPermConfig struct {
	Read          bool `yaml:"read"`
	AddCrawler    bool `yaml:"addCrawler"`
	UpateCrawler  bool `yaml:"upateCrawler"`
	RemoveCrawler bool `yaml:"removeCrawler"`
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

type AdminPermConfig struct {
	Org            OrgPermConfig        `yaml:"org"`
	User           UserPermConfig       `yaml:"user"`
	Project        ProjectPermConfig    `yaml:"project"`
	ProjectMember  ProjectMemberConfig  `yaml:"projectMember"`
	Menu           MenuConfig           `yaml:"menu"`
	Ad             AdConfig             `yaml:"ad"`
	AppStore       AppStoreConfig       `yaml:"appstore"`
	BookStore      BookStoreConfig      `yaml:"bookstore"`
	DockerTemplate DockerTemplateConfig `yaml:"dockerTemplate"`
	Rss            RssPermConfig        `yaml:"rss"`
	PubSearch      PubSearchPermConfig  `yaml:"pubSearch"`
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
		AdPerm: &admin_auth_api.AdPerm{
			Read:      perm.Ad.Read,
			Add:       perm.Ad.Add,
			Remove:    perm.Ad.Remove,
			SetWeight: perm.Ad.SetWeight,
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
		BookStorePerm: &admin_auth_api.BookStorePerm{
			Read:       perm.BookStore.Read,
			AddCate:    perm.BookStore.AddCate,
			UpdateCate: perm.BookStore.UpdateCate,
			RemoveCate: perm.BookStore.RemoveCate,
			AddBook:    perm.BookStore.AddBook,
			UpdateBook: perm.BookStore.UpdateBook,
			RemoveBook: perm.BookStore.RemoveBook,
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
		RssPerm: &admin_auth_api.RssPerm{
			Read:          perm.Rss.Read,
			AddCrawler:    perm.Rss.AddCrawler,
			UpateCrawler:  perm.Rss.UpateCrawler,
			RemoveCrawler: perm.Rss.RemoveCrawler,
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
