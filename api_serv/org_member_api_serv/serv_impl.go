package org_member_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/proto-gen-go.git/org_member_api"
)

type OrgMemberApiImpl struct {
	org_member_api.UnimplementedOrgMemberApiServer
}

func (apiImpl *OrgMemberApiImpl) GenInvite(ctx context.Context, req *org_member_api.GenInviteRequest) (*org_member_api.GenInviteResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) ListInvite(ctx context.Context, req *org_member_api.ListInviteRequest) (*org_member_api.ListInviteResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) RemoveInvite(ctx context.Context, req *org_member_api.RemoveInviteRequest) (*org_member_api.RemoveInviteResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) Join(ctx context.Context, req *org_member_api.JoinRequest) (*org_member_api.JoinResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) Leave(ctx context.Context, req *org_member_api.LeaveRequest) (*org_member_api.LeaveResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) RemoveMember(ctx context.Context, req *org_member_api.RemoveMemberRequest) (*org_member_api.RemoveMemberResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) MoveMember(ctx context.Context, req *org_member_api.MoveMemberRequest) (*org_member_api.MoveMemberResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *OrgMemberApiImpl) ListMember(ctx context.Context, req *org_member_api.ListMemberRequest) (*org_member_api.ListMemberResponse, error) {
	//TODO
	return nil, nil
}
