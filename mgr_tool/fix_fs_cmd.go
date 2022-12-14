package main

import (
	"context"
	"math"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

var fixFsCmd = &cobra.Command{
	Use:  "fixFs",
	RunE: fixFs,
}

func fixFs(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	err = fixProjectFs()
	if err != nil {
		return err
	}
	err = fixUserFs()
	if err != nil {
		return err
	}
	return nil
}

func fixProjectFs() error {
	prjItemList, err := project_dao.ProjectInfoDao.ListAll(context.Background(), 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, prjItem := range prjItemList {
		changePrj := false
		if prjItem.ChannelFsId == "" {
			prjItem.ChannelFsId = uuid.NewString()
			changePrj = true
		}
		if prjItem.WorkSnapShotFsId == "" {
			prjItem.WorkSnapShotFsId = uuid.NewString()
			changePrj = true
		}
		if prjItem.IssueFsId == "" {
			prjItem.IssueFsId = uuid.NewString()
			changePrj = true
		}
		if prjItem.EbookFsId == "" {
			prjItem.EbookFsId = uuid.NewString()
			changePrj = true
		}
		if prjItem.ProjectFsId == "" {
			prjItem.ProjectFsId = uuid.NewString()
			changePrj = true
		}
		if prjItem.DocFsId == "" {
			prjItem.DocFsId = uuid.NewString()
			changePrj = true
		}
		if prjItem.ArtifactFsId == "" {
			prjItem.ArtifactFsId = uuid.NewString()
			changePrj = true
		}
		if changePrj {
			err = project_dao.ProjectInfoDao.UpdateProject(context.Background(), prjItem)
			if err != nil {
				return err
			}
		}
		err = createFs(prjItem.ChannelFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
		err = createFs(prjItem.WorkSnapShotFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
		err = createFs(prjItem.IssueFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
		err = createFs(prjItem.EbookFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
		err = createFs(prjItem.ProjectFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
		err = createFs(prjItem.DocFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
		err = createFs(prjItem.ArtifactFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT, prjItem.ProjectId)
		if err != nil {
			return err
		}
	}
	return nil
}

func fixUserFs() error {
	userItemList, err := user_dao.UserInfoDao.ListAll(context.Background(), false, 0, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, userItem := range userItemList {
		changeUser := false
		if userItem.UserFsId == "" {
			userItem.UserFsId = uuid.NewString()
			changeUser = true
		}
		if changeUser {
			err = user_dao.UserInfoDao.UpdateUser(context.Background(), userItem)
			if err != nil {
				return err
			}
		}
		err = createFs(userItem.UserFsId, fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_USER, userItem.UserId)
		if err != nil {
			return err
		}
	}
	return nil
}

func createFs(fsId string, ownerType fs_api.FS_OWNER_TYPE, ownerId string) error {
	exist, err := fs_dao.FsInfoDao.Exist(context.Background(), fsId)
	if err != nil {
		return err
	}
	if exist {
		return nil
	}
	err = fs_dao.FsInfoDao.Insert(context.Background(), &fs_dao.FsInfoDbItem{
		FsId:      fsId,
		OwnerType: int32(ownerType),
		OwnerId:   ownerId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}
	return nil
}
