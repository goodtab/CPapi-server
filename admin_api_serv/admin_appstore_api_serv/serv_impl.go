//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_appstore_api_serv

import (
	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/proto-gen-go.git/appstore_api"
)

type AppstoreAdminImpl struct {
	appstore_api.UnimplementedAppstoreAdminApiServer
	adminCfg *config.AdminCfg
}

func NewAppstoreAdminImpl(adminCfg *config.AdminCfg) *AppstoreAdminImpl {
	return &AppstoreAdminImpl{adminCfg: adminCfg}
}
