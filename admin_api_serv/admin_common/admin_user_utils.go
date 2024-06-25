//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_common

import (
	"context"

	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/admin_auth_api"
)

func GetAdminUserConfig(ctx context.Context, adminCfg *config.AdminCfg, adminUserName string) (*admin_auth_api.AdminUserInfo, error) {
	if adminUserName == adminCfg.SuperUser {
		return &admin_auth_api.AdminUserInfo{
			UserName: adminCfg.SuperUser,
			UserDesc: "",
			PubKey:   adminCfg.SuperPubKey,
			PermInfo: &admin_auth_api.AdminPermInfo{
				UserPerm: &admin_auth_api.UserPerm{
					Read:           true,
					Create:         true,
					SetState:       true,
					ResetPassword:  true,
					SetTestAccount: true,
				},
				ProjectPerm: &admin_auth_api.ProjectPerm{
					Read:        true,
					Update:      true,
					AccessEvent: true,
				},
				ProjectMemberPerm: &admin_auth_api.ProjectMemberPerm{
					Read: true,
				},
				MenuPerm: &admin_auth_api.MenuPerm{
					Read:   true,
					Add:    true,
					Remove: true,
					Update: true,
				},
				AppStorePerm: &admin_auth_api.AppStorePerm{
					Read:       true,
					AddCate:    true,
					UpdateCate: true,
					RemoveCate: true,
					AddApp:     true,
					UpdateApp:  true,
					RemoveApp:  true,
				},
				DockerTemplatePerm: &admin_auth_api.DockerTemplatePerm{
					Read:           true,
					CreateCate:     true,
					UpdateCate:     true,
					RemoveCate:     true,
					CreateApp:      true,
					UpdateApp:      true,
					RemoveApp:      true,
					CreateTemplate: true,
					RemoveTemplate: true,
				},
				DevContainerPerm: &admin_auth_api.DevContainerPerm{
					Read:                 true,
					AddPackage:           true,
					RemovePackage:        true,
					AddPackageVersion:    true,
					RemovePackageVersion: true,
				},
				IdeaStorePerm: &admin_auth_api.IdeaStorePerm{
					Read:            true,
					CreateStoreCate: true,
					UpdateStoreCate: true,
					RemoveStoreCate: true,
					CreateStore:     true,
					UpdateStore:     true,
					MoveStore:       true,
					RemoveStore:     true,
					CreateIdea:      true,
					UpdateIdea:      true,
					MoveIdea:        true,
					RemoveIdea:      true,
				},
				WidgetStorePerm: &admin_auth_api.WidgetStorePerm{
					Read:         true,
					AddWidget:    true,
					UpdateWidget: true,
					RemoveWidget: true,
				},
				SwStorePerm: &admin_auth_api.SwStorePerm{
					Read:           true,
					AddCate:        true,
					UpdateCate:     true,
					RemoveCate:     true,
					AddSoftWare:    true,
					UpdateSoftWare: true,
					RemoveSoftWare: true,
				},
				SkillCenterPerm: &admin_auth_api.SkillCenterPerm{
					Read:           true,
					CreateCate:     true,
					UpdateCate:     true,
					RemoveCate:     true,
					CreateFolder:   true,
					UpdateFolder:   true,
					RemoveFolder:   true,
					MoveFolder:     true,
					CreatePoint:    true,
					UpdatePoint:    true,
					RemovePoint:    true,
					MovePoint:      true,
					AddResource:    true,
					UpdateResource: true,
					RemoveResource: true,
					AddQuestion:    true,
					UpdateQuestion: true,
					RemoveQuestion: true,
				},
				OrgPerm: &admin_auth_api.OrgPerm{
					Read:   true,
					Update: true,
				},
				OrgMemberPerm: &admin_auth_api.OrgMemberPerm{
					Read: true,
				},
				KeywordPerm: &admin_auth_api.KeywordPerm{
					Read:   true,
					Add:    true,
					Remove: true,
				},
				GitVpPerm: &admin_auth_api.GitVpPerm{
					Read:           true,
					RenewSecret:    true,
					AddVpSource:    true,
					UpdateVpSource: true,
					RemoveVpSource: true,
					RemoveVp:       true,
				},
				SuperAdminUser: true,
			},
		}, nil
	}
	userItem, err := dao.AdminUserDao.Get(ctx, adminUserName)
	if err != nil {
		return nil, err
	}
	return userItem.ToAdminUserInfo()
}
