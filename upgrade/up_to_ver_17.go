package upgrade

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/fs_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/fs_api"
	"github.com/google/uuid"
)

type UpToVer17 struct{}

func (up *UpToVer17) Exec(ctx context.Context) error {
	exist, err := fs_dao.GlobalFsDao.ExistPubSearchFs(ctx)
	if err != nil {
		return err
	}
	if !exist {
		dtFsId := uuid.NewString()
		err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
			FsId:      dtFsId,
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
		err = fs_dao.GlobalFsDao.InsertPubSearchFs(ctx, dtFsId)
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 17)
}
