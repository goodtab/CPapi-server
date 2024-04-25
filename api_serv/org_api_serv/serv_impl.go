package org_api_serv

import (
	"atomgit.com/openlinksaas/proto-gen-go.git/org_api"
)

type OrgApiImpl struct {
	org_api.UnimplementedOrgApiServer
	fsRemoteAddr string
}

func NewOrgApiImpl(fsRemoteAddr string) *OrgApiImpl {
	return &OrgApiImpl{fsRemoteAddr: fsRemoteAddr}
}
