package dao

import (
	"context"
)

type UpToVer3 struct{}

func (up *UpToVer3) Exec(ctx context.Context) error {
	//项目应用已被移除
	return VersionDao.Set(ctx, VERSION_KEY_SCHEMA, 3)
}
