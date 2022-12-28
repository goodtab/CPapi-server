package dao

import (
	"context"
	"math"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

type UpToVer2 struct{}

func (up *UpToVer2) Exec(ctx context.Context) error {
	prjList, err := project_dao.ProjectInfoDao.ListAll(ctx, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, prj := range prjList {
		err = up.processCounter(ctx, prj.ProjectId)
		if err != nil {
			return err
		}
		err = up.processFs(ctx, prj)
		if err != nil {
			return err
		}
	}
	return VersionDao.Set(ctx, VERSION_KEY_SCHEMA, 2)
}

//处理缺失的测试用例ID计数器
func (up *UpToVer2) processCounter(ctx context.Context, projectId string) error {
	exist, err := project_dao.ProjectCounterDao.Exist(ctx, projectId, project_dao.COUNTER_KEY_TEST_CASE_ID)
	if err != nil {
		return err
	}
	if !exist {
		err = project_dao.ProjectCounterDao.Insert(ctx, projectId, project_dao.COUNTER_KEY_TEST_CASE_ID)
		if err != nil {
			return err
		}
	}
	return nil
}

//处理测试用例存储空间
func (up *UpToVer2) processFs(ctx context.Context, projectItem *project_dao.ProjectInfoDbItem) error {
	if projectItem.TestCaseFsId != "" {
		return nil
	}
	projectItem.TestCaseFsId = uuid.NewString()

	dbSess, err := StartSession()
	if err != nil {
		return err
	}
	defer EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err2 := fs_dao.FsInfoDao.Insert(sessCtx, &fs_dao.FsInfoDbItem{
			FsId:      projectItem.TestCaseFsId,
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
