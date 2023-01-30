package admin_common

import (
	"fmt"

	"jihulab.com/linksaas/server/api-server/config"
)

func GetAdminUserConfig(adminCfgPath, adminUserName string) (*config.AdminUserConfig, error) {
	adminUserCfgList, err := config.LoadAdminUserConfig(adminCfgPath)
	if err != nil {
		return nil, err
	}
	for _, adminUserCfg := range adminUserCfgList {
		if adminUserCfg.UserName == adminUserName {
			return adminUserCfg, nil
		}
	}
	return nil, fmt.Errorf("no admin user found")
}
