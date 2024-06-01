//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_center_api_serv

import (
	"context"
	"strings"

	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
)

type SkillCenterAdminApiImpl struct {
	skill_center_api.UnimplementedSkillCenterAdminApiServer
	adminCfg *config.AdminCfg
}

func NewSkillCenterAdminApiImpl(adminCfg *config.AdminCfg) *SkillCenterAdminApiImpl {
	return &SkillCenterAdminApiImpl{adminCfg: adminCfg}
}

func (apiImpl *SkillCenterAdminApiImpl) adjustFullName(ctx context.Context, cateId string, filterPointId bool, pointId string) error {
	folderItemList, err := skill_center_dao.FolderDao.List(ctx, cateId, false, "")
	if err != nil {
		return err
	}
	folderItemMap := map[string]*skill_center_dao.SkillFolderInfoDbItem{}
	for _, folderItem := range folderItemList {
		folderItemMap[folderItem.FolderId] = folderItem
	}

	pointItemList := []*skill_center_dao.SkillPointInfoDbItem{}
	if filterPointId {
		pointItem, err := skill_center_dao.PointDao.Get(ctx, cateId, pointId)
		if err != nil {
			return err
		}
		pointItemList = append(pointItemList, pointItem)
	} else {
		pointItemList, err = skill_center_dao.PointDao.List(ctx, cateId, false, "")
		if err != nil {
			return err
		}
	}
	for _, pointItem := range pointItemList {
		fullPointName := apiImpl.calcFullPointName(folderItemMap, pointItem.ParentFolderId, pointItem.PointName)
		if fullPointName != pointItem.FullPointName {
			err = skill_center_dao.PointDao.UpdateFullPointName(ctx, cateId, pointItem.PointId, fullPointName)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (apiImpl *SkillCenterAdminApiImpl) calcFullPointName(folderItemMap map[string]*skill_center_dao.SkillFolderInfoDbItem, folderId, pointName string) string {
	tmpNameList := []string{}
	if folderId == "" {
		return "/" + pointName
	}
	tmpFolderId := folderId
	for i := 0; i < 99; i++ { //防止死循环
		if tmpFolderId == "" {
			break
		}
		folderItem, ok := folderItemMap[tmpFolderId]
		if !ok {
			break
		}
		tmpNameList = append(tmpNameList, folderItem.FolderName)
		tmpFolderId = folderItem.ParentFolderId
	}
	nameList := []string{}
	for i := len(tmpNameList) - 1; i >= 0; i-- {
		nameList = append(nameList, tmpNameList[i])
	}
	nameList = append(nameList, pointName)

	return "/" + strings.Join(nameList, "/")
}
