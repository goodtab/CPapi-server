package dao

import (
	"context"

	"github.com/google/uuid"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
)

type UpToVer10 struct{}

func (up *UpToVer10) Exec(ctx context.Context) error {
	exist, err := fs_dao.GlobalFsDao.ExistBookStoreFs(ctx)
	if err != nil {
		return err
	}
	if !exist {
		bookStoreFsId := uuid.NewString()
		err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
			FsId:      bookStoreFsId,
			OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_GLOBAL),
			OwnerId:   "",
			Status: fs_dao.FsStatusDbItem{
				FileCount:     0,
				TotalFileSize: 0,
			},
		})
		if err != nil {
			return err
		}
		err = fs_dao.GlobalFsDao.InsertBookStoreFs(ctx, bookStoreFsId)
		if err != nil {
			return err
		}
	}
	return VersionDao.Set(ctx, VERSION_KEY_SCHEMA, 10)
}
