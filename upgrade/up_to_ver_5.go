package upgrade

import (
	"context"
	"math"

	"github.com/google/uuid"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
)

type UpToVer5 struct{}

/*
 * 修复用户的默认文档空间
 */
func (up *UpToVer5) Exec(ctx context.Context) error {
	userItemList, err := user_dao.UserInfoDao.ListAll(ctx, false, 0, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, userItem := range userItemList {
		err = up.processDefaultKbSpace(ctx, userItem)
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 5)
}

func (up *UpToVer5) processDefaultKbSpace(ctx context.Context, userItem *user_dao.UserInfoDbItem) error {
	if userItem.DefaultKbSpaceId != "" {
		exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, userItem.UserId, userItem.DefaultKbSpaceId)
		if err != nil {
			return err
		}
		if !exist {
			err = user_kb_dao.UserKbSpaceInfoDao.Insert(ctx, &user_kb_dao.KbSpaceInfoDbItem{
				SpaceId: userItem.DefaultKbSpaceId,
				BasicInfo: user_kb_dao.BasicKbSpaceInfoDbItem{
					SpaceName: "我的文档",
				},
				CreateTime:  userItem.CreateTime,
				UpdateTime:  userItem.CreateTime,
				Default:     true,
				OwnerUserId: userItem.UserId,
				KbSpaceType: uint32(user_kb_api.KB_SPACE_TYPE_KB_SPACE_PRIVATE),
				SshPubKey:   "",
				DocCount:    0,
			})
			if err != nil {
				return err
			}
		}
	} else {
		//找出存在的默认空间
		tmpDefaultSpaceId := ""
		spaceItemList, err := user_kb_dao.UserKbSpaceInfoDao.List(ctx, userItem.UserId)
		if err != nil {
			return err
		}
		for _, spaceItem := range spaceItemList {
			if spaceItem.Default {
				tmpDefaultSpaceId = spaceItem.SpaceId
				break
			}
		}
		if tmpDefaultSpaceId != "" {
			err = user_dao.UserInfoDao.UpdateDefaultKbSpaceId(ctx, userItem.UserId, tmpDefaultSpaceId)
			if err != nil {
				return err
			}
		} else {
			tmpDefaultSpaceId = uuid.NewString()
			err = user_kb_dao.UserKbSpaceInfoDao.Insert(ctx, &user_kb_dao.KbSpaceInfoDbItem{
				SpaceId: tmpDefaultSpaceId,
				BasicInfo: user_kb_dao.BasicKbSpaceInfoDbItem{
					SpaceName: "我的文档",
				},
				CreateTime:  userItem.CreateTime,
				UpdateTime:  userItem.CreateTime,
				Default:     true,
				OwnerUserId: userItem.UserId,
				KbSpaceType: uint32(user_kb_api.KB_SPACE_TYPE_KB_SPACE_PRIVATE),
				SshPubKey:   "",
				DocCount:    0,
			})
			if err != nil {
				return err
			}
			err = user_dao.UserInfoDao.UpdateDefaultKbSpaceId(ctx, userItem.UserId, tmpDefaultSpaceId)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
