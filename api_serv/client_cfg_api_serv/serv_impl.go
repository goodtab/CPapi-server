//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package client_cfg_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao/client_cfg_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/client_cfg_api"
)

type ClientCfgApiImpl struct {
	client_cfg_api.UnimplementedClientCfgApiServer
	servCfg *config.ServerConfig
}

func NewClientCfgApiImpl(servCfg *config.ServerConfig) *ClientCfgApiImpl {
	return &ClientCfgApiImpl{
		servCfg: servCfg,
	}
}

func (apiImpl *ClientCfgApiImpl) GetCfg(ctx context.Context, req *client_cfg_api.GetCfgRequest) (*client_cfg_api.GetCfgResponse, error) {
	menuItemList, err := client_cfg_dao.ExtraMenuDao.List(ctx)
	if err != nil {
		return nil, err
	}
	itemList := []*client_cfg_api.ExtraMenuItem{}
	for _, menuItem := range menuItemList {
		itemList = append(itemList, menuItem.ToExtraMenuItem())
	}

	return &client_cfg_api.GetCfgResponse{
		ItemList: itemList,
		ServerCap: &client_cfg_api.ServerCap{
			ProjectDoc:     true,
			Sprit:          true,
			Issue:          true,
			ProjectSetting: true,
		},
		CanInvite:       apiImpl.servCfg.ClientCfg.CanInvite,
		CanRegister:     apiImpl.servCfg.ClientCfg.CanRegister,
		EnableAdmin:     apiImpl.servCfg.Admin.Enable,
		AtomGitClientId: apiImpl.servCfg.AtomGit.ClientId,
		GiteeClientId:   apiImpl.servCfg.Gitee.ClientId,
		JihulabClientId: apiImpl.servCfg.Jihulab.ClientId,
		ServerTime:      time.Now().UnixNano() / 1e6,
		DisableLogin:    apiImpl.servCfg.ClientCfg.DisableLogin,
	}, nil
}
