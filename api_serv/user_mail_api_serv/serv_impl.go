//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_mail_api_serv

import (
	"atomgit.com/openlinksaas-org/proto-gen-go.git/user_mail_api"

	"atomgit.com/openlinksaas-org/api-server/config"
)

type UserMailApiImpl struct {
	user_mail_api.UnimplementedUserMailApiServer
	clientCfg *config.ClientCfg
}

func NewUserMailApiImpl(clientCfg *config.ClientCfg) *UserMailApiImpl {
	return &UserMailApiImpl{
		clientCfg: clientCfg,
	}
}
