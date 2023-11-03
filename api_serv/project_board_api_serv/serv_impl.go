package project_board_api_serv

import (
	"jihulab.com/linksaas/proto-gen-go/project_board_api"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
)

type ProjectBoardApiImpl struct {
	project_board_api.UnimplementedProjectBoardApiServer
}

func (apiImpl *ProjectBoardApiImpl) checkCanUpdate(userId string, projectItem *project_dao.ProjectInfoDbItem, roleItem *project_dao.RoleInfoDbItem, entryItem *project_entry_dao.EntryInfoDbItem) bool {
	if projectItem.Closed {
		return false
	}
	if userId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin || userId == entryItem.CreateUserId {
		return true
	}
	if entryItem.EntryPerm.UpdateForAll {
		return true
	}
	canUpdate := false
	for _, cmpUserId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if cmpUserId == userId {
			canUpdate = true
		}
	}
	return canUpdate
}
