package upgrade

import (
	"context"
	"math"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/chat_dao"
	"atomgit.com/openlinksaas/api-server/dao/fs_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/fs_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type UpToVer26 struct{}

func (up *UpToVer26) Exec(ctx context.Context) error {
	prjList, err := project_dao.ProjectInfoDao.ListAll(ctx, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, prj := range prjList {
		err = up.fixProject(ctx, prj)
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 26)
}

func (up *UpToVer26) fixProject(ctx context.Context, projectItem *project_dao.ProjectInfoDbItem) error {
	if projectItem.DefaultChatGroupId != "" && projectItem.ChatGroupFsId != "" {
		return nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		if projectItem.DefaultChatGroupId == "" {
			projectItem.DefaultChatGroupId = uuid.NewString()
			err = chat_dao.GroupDao.Insert(sessCtx, &chat_dao.ChatGroupInfoDbItem{
				ChatGroupId: projectItem.DefaultChatGroupId,
				ProjectId:   projectItem.ProjectId,
				Title:       "全体成员",
				System:      true,
				OwnerUserId: projectItem.OwnerUserId,
				LastMsgId:   "",
			})
			if err != nil {
				return nil, err
			}
		}
		if projectItem.ChatGroupFsId == "" {
			projectItem.ChatGroupFsId = uuid.NewString()
			err = fs_dao.FsInfoDao.Insert(sessCtx, &fs_dao.FsInfoDbItem{
				FsId:      projectItem.ChatGroupFsId,
				OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
				OwnerId:   projectItem.ProjectId,
				Status:    fs_dao.FsStatusDbItem{},
			})
			if err != nil {
				return nil, err
			}
		}
		err = project_dao.ProjectInfoDao.UpdateProject(sessCtx, projectItem)
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}
