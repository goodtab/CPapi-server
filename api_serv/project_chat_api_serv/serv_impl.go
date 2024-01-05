package project_chat_api_serv

import (
	"atomgit.com/openlinksaas/api-server/dao/chat_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_chat_api"
)

type ProjectChatApiImpl struct {
	project_chat_api.UnimplementedProjectChatApiServer
}

func (apiImpl *ProjectChatApiImpl) calcUserPerm(groupItem *chat_dao.ChatGroupInfoDbItem, userId string, projectItem *project_dao.ProjectInfoDbItem, roleItem *project_dao.RoleInfoDbItem) *project_chat_api.UserPerm {
	if groupItem.System {
		return &project_chat_api.UserPerm{
			CanChangeOwner:  false,
			CanUpdateMember: false,
			CanLeave:        false,
			CanUpdate:       false,
			CanRemove:       false,
		}
	}
	canChangeOwner := false
	canUpdateMember := false
	canLeave := true
	canUpdate := false
	canRemove := false

	if groupItem.OwnerUserId == userId || projectItem.OwnerUserId == userId || roleItem.BasicInfo.Admin {
		canChangeOwner = true
		canUpdateMember = true
		canUpdate = true
		canRemove = true
	}
	if groupItem.OwnerUserId == userId {
		canLeave = false
	}
	return &project_chat_api.UserPerm{
		CanChangeOwner:  canChangeOwner,
		CanUpdateMember: canUpdateMember,
		CanLeave:        canLeave,
		CanUpdate:       canUpdate,
		CanRemove:       canRemove,
	}
}
