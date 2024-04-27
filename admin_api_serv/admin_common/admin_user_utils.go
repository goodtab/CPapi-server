//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_common

import (
	"fmt"

	"atomgit.com/openlinksaas/api-server/config"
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
