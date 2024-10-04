//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/watch_dao"
)

type UpToVer42 struct{}

func (up *UpToVer42) Exec(ctx context.Context) error {
	//清除关注中的所有数据标注
	watchItemList, err := watch_dao.MyWatchDao.ListAllEntry(ctx)
	if err != nil {
		return err
	}
	for _, watchItem := range watchItemList {
		entryItem, err := project_entry_dao.EntryDao.Get(ctx, watchItem.TargetId, watchItem.ProjectId)
		if err != nil {
			continue
		}
		// ENTRY_TYPE_DATA_ANNO = 6
		if entryItem.EntryType == 6 {
			err = watch_dao.MyWatchDao.Remove(ctx, watchItem.ProjectId, watchItem.UserId, watchItem.TargetId, watchItem.TargetType)
			if err != nil {
				continue
			}
		}
	}
	//清除评论中的所有数据标注
	commentItemList, err := comment_dao.CommentDao.ListAllEntry(ctx)
	if err != nil {
		return err
	}
	for _, commentItem := range commentItemList {
		entryItem, err := project_entry_dao.EntryDao.Get(ctx, commentItem.TargetId, commentItem.ProjectId)
		if err != nil {
			continue
		}
		// ENTRY_TYPE_DATA_ANNO = 6
		if entryItem.EntryType == 6 {
			err = comment_dao.CommentDao.Remove(ctx, commentItem.CommentId, commentItem.ProjectId, commentItem.TargetType, commentItem.TargetId)
			if err != nil {
				return err
			}
		}
	}
	//删除entry中数据标注入口
	err = project_entry_dao.EntryDao.RemoveAllDataAnno(ctx)
	if err != nil {
		return nil
	}
	//删除回收站数据标注入口
	err = project_dao.RecycleDao.RemoveAllDataAnno(ctx)
	if err != nil {
		return err
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 42)
}
