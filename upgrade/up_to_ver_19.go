package upgrade

import (
	"context"
	"math"

	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

type UpToVer19 struct{}

func (up *UpToVer19) Exec(ctx context.Context) error {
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
	for _, prj := range prjList {
		err = up.fixCiCdToken(ctx, prj.ProjectId)
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 19)
}

func (up *UpToVer19) processFs(ctx context.Context, projectItem *project_dao.ProjectInfoDbItem) error {
	if projectItem.CiCdFsId != "" {
		return nil
	}
	projectItem.CiCdFsId = uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err2 := fs_dao.FsInfoDao.Insert(sessCtx, &fs_dao.FsInfoDbItem{
			FsId:      projectItem.CiCdFsId,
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

func (up *UpToVer19) fixCiCdToken(ctx context.Context, projectId string) error {
	exist, err := cicd_dao.TokenDao.Exist(ctx, projectId)
	if err != nil {
		return err
	}
	if !exist {
		err = cicd_dao.TokenDao.Insert(ctx, &cicd_dao.TokenDbItem{
			ProjectId: projectId,
			Token:     uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")),
		})
		if err != nil {
			return err
		}
	}
	return nil
}
