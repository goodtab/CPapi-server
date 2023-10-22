package upgrade

import (
	"context"
	"math"

	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
)

type UpToVer20 struct{}

func (up *UpToVer20) Exec(ctx context.Context) error {
	prjList, err := project_dao.ProjectInfoDao.ListAll(ctx, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, prj := range prjList {
		err = up.buildDocEntry(ctx, prj.ProjectId)
		if err != nil {
			return err
		}
		err = up.buildSpritEntry(ctx, prj.ProjectId)
		if err != nil {
			return err
		}
	}

	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 20)
}

func (up *UpToVer20) buildDocEntry(ctx context.Context, projectId string) error {
	docItemList, err := project_doc_dao.DocDao.List(ctx, &project_doc_dao.ListDocParam{
		ProjectId:     projectId,
		SkipPermCheck: true,
	}, 0, 9999)
	if err != nil {
		return err
	}
	for _, docItem := range docItemList {
		//不判断错误
		project_entry_dao.EntryDao.Insert(ctx, &project_entry_dao.EntryInfoDbItem{
			EntryId:    docItem.DocId,
			ProjectId:  projectId,
			EntryType:  uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC),
			EntryTitle: docItem.BaseInfo.Title,
			MarkRemove: false,
			TagIdList:  []string{},
			EntryPerm: project_entry_dao.EntryPermDbItem{
				UpdateForAll:          docItem.BaseInfo.DocPerm.WriteForAll,
				ExtraUpdateUserIdList: docItem.BaseInfo.DocPerm.ExtraWriteUserIdList,
			},
			ExtraSpritInfo: nil,
			CreateUserId:   docItem.CreateUserId,
			CreateTime:     docItem.CreateTime,
			UpdateUserId:   docItem.UpdateUserId,
			UpdateTime:     docItem.UpdateTime,
		})
	}
	return nil
}

func (up *UpToVer20) buildSpritEntry(ctx context.Context, projectId string) error {
	spritItemList, err := issue_dao.SpritDao.List(ctx, projectId, 0, 9999)
	if err != nil {
		return err
	}
	for _, spritItem := range spritItemList {
		//不判断错误
		project_entry_dao.EntryDao.Insert(ctx, &project_entry_dao.EntryInfoDbItem{
			EntryId:    spritItem.SpritId,
			ProjectId:  projectId,
			EntryType:  uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT),
			EntryTitle: spritItem.BasicInfo.Title,
			MarkRemove: false,
			TagIdList:  []string{},
			EntryPerm: project_entry_dao.EntryPermDbItem{
				UpdateForAll:          true,
				ExtraUpdateUserIdList: []string{},
			},
			ExtraSpritInfo: &project_entry_dao.ExtraSpritInfoDbItem{
				StartTime:      spritItem.BasicInfo.StartTime,
				EndTime:        spritItem.BasicInfo.EndTime,
				NonWorkDayList: spritItem.BasicInfo.NonWorkDayList,
			},
			CreateUserId: spritItem.CreateUserId,
			CreateTime:   spritItem.CreateTime,
			UpdateUserId: spritItem.UpdateUserId,
			UpdateTime:   spritItem.UpdateTime,
		})
	}
	return nil
}
