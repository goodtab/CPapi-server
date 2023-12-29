package project_entry_api_serv

import (
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
)

func (apiImpl *ProjectEntryApiImpl) checkCanUpdate(sessionItem *dao.SessionDbItem, projectItem *project_dao.ProjectInfoDbItem,
	roleItem *project_dao.RoleInfoDbItem, entryItem *project_entry_dao.EntryInfoDbItem) bool {
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		return true
	}
	if entryItem.MarkRemove {
		return false
	}
	if entryItem.CreateUserId == sessionItem.UserId {
		return true
	}
	if entryItem.EntryPerm.UpdateForAll {
		return true
	}
	for _, userId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if userId == sessionItem.UserId {
			return true
		}
	}
	return false
}
