package dao

import (
	"context"
)

type UpToVer2 struct{}

func (up *UpToVer2) Exec(ctx context.Context) error {
	//do nothing
	return VersionDao.Set(ctx, VERSION_KEY_SCHEMA, 2)
}
