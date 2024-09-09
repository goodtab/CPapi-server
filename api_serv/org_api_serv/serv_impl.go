//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package org_api_serv

import (
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_api"
)

type OrgApiImpl struct {
	org_api.UnimplementedOrgApiServer
	fsRemoteAddr string
}

func NewOrgApiImpl(fsRemoteAddr string) *OrgApiImpl {
	return &OrgApiImpl{fsRemoteAddr: fsRemoteAddr}
}
