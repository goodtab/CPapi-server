//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"
	"math"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/fs_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/fs_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type UpToVer4 struct{}

func (up *UpToVer4) Exec(ctx context.Context) error {
	prjList, err := project_dao.ProjectInfoDao.ListAll(ctx, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, prj := range prjList {
		err = up.processFs(ctx, prj)
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 4)
}

// 处理项目需求存储空间
func (up *UpToVer4) processFs(ctx context.Context, projectItem *project_dao.ProjectInfoDbItem) error {
	if projectItem.RequireMentFsId != "" {
		return nil
	}
	projectItem.RequireMentFsId = uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err2 := fs_dao.FsInfoDao.Insert(sessCtx, &fs_dao.FsInfoDbItem{
			FsId:      projectItem.RequireMentFsId,
			OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
			OwnerId:   projectItem.ProjectId,
			Status:    fs_dao.FsStatusDbItem{},
		})
		if err2 != nil {
			return nil, err2
		}
		err2 = project_dao.ProjectInfoDao.UpdateProject(sessCtx, projectItem)
		if err2 != nil {
			return nil, err2
		}
		return nil, nil
	})
	return err
}
