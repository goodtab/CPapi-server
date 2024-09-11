//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package org_forum_api_serv

import (
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_forum_api"
)

type OrgForumApiImpl struct {
	org_forum_api.UnimplementedOrgForumApiServer
	fsRemoteAddr string
}

func NewOrgForumApiImpl(fsRemoteAddr string) *OrgForumApiImpl {
	return &OrgForumApiImpl{
		fsRemoteAddr: fsRemoteAddr,
	}
}
