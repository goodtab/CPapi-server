package project_entry_api_serv

import (
	"context"
	"fmt"
	"math"

	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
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

func (apiImpl *ProjectEntryApiImpl) getFolderMap(ctx context.Context, projectId string) (map[string]*project_entry_dao.EntryInfoDbItem, error) {
	entryItemList, err := project_entry_dao.EntryDao.List(ctx, projectId, &project_entry_api.ListParam{}, []string{}, 0, math.MaxInt64)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*project_entry_dao.EntryInfoDbItem{}
	for _, entryItem := range entryItemList {
		retMap[entryItem.EntryId] = entryItem
	}
	return retMap, nil
}

func (apiImpl *ProjectEntryApiImpl) calcPathList(folderId string, folderMap map[string]*project_entry_dao.EntryInfoDbItem) ([]*project_entry_api.FolderInfo, error) {
	retList := []*project_entry_api.FolderInfo{}
	tmpFolderId := folderId

	for i := 0; i < 99; i++ {
		if tmpFolderId == "" {
			break
		}
		folderInfo := folderMap[tmpFolderId]
		if folderInfo == nil {
			return nil, fmt.Errorf("miss folder")
		}
		retList = append([]*project_entry_api.FolderInfo{
			{
				FolderId:   folderInfo.EntryId,
				FolderName: folderInfo.EntryTitle,
			},
		}, retList...)
		tmpFolderId = folderInfo.FolderId
	}
	return retList, nil
}
