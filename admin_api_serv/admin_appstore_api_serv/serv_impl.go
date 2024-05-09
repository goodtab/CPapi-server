//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_appstore_api_serv

import "atomgit.com/openlinksaas/proto-gen-go.git/appstore_api"

type AppstoreAdminImpl struct {
	appstore_api.UnimplementedAppstoreAdminApiServer
	adminCfgPath string
}

func NewAppstoreAdminImpl(adminCfgPath string) *AppstoreAdminImpl {
	return &AppstoreAdminImpl{adminCfgPath: adminCfgPath}
}
