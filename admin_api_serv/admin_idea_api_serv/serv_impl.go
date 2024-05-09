//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_idea_api_serv

import "atomgit.com/openlinksaas/proto-gen-go.git/idea_store_api"

type IdeaStoreAdminApiImpl struct {
	idea_store_api.UnimplementedIdeaStoreAdminApiServer
	adminCfgPath string
}

func NewIdeaStoreAdminApiImpl(adminCfgPath string) *IdeaStoreAdminApiImpl {
	return &IdeaStoreAdminApiImpl{adminCfgPath: adminCfgPath}
}
