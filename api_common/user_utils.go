package api_common

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
)

func CreateUser(ctx context.Context, userId, userName, displayName, logoUri, passwd string) error {
	nowTime := time.Now().UnixNano() / 1e6
	//创建默认文件系统
	userFsId := uuid.NewString()
	err := fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      userFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_USER),
		OwnerId:   userId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}
	//创建默认文档空间
	defaultSpaceId := uuid.NewString()
	err = user_kb_dao.UserKbSpaceInfoDao.Insert(ctx, &user_kb_dao.KbSpaceInfoDbItem{
		SpaceId: defaultSpaceId,
		BasicInfo: user_kb_dao.BasicKbSpaceInfoDbItem{
			SpaceName: "我的文档",
		},
		CreateTime:  nowTime,
		UpdateTime:  nowTime,
		Default:     true,
		OwnerUserId: userId,
		KbSpaceType: uint32(user_kb_api.KB_SPACE_TYPE_KB_SPACE_PRIVATE),
		SshPubKey:   "",
		DocCount:    0,
	})
	if err != nil {
		return err
	}
	//创建互评总得分对象
	err = appraise_dao.UserScoreDao.Insert(ctx, &appraise_dao.UserScoreDbItem{
		UserId: userId,
	})
	if err != nil {
		return err
	}
	//创建用户
	err = user_dao.UserInfoDao.Insert(ctx, &user_dao.UserInfoDbItem{
		UserId:   userId,
		UserName: userName,
		BasicInfo: user_dao.BasicUserInfoDbItem{
			DisplayName: displayName,
			LogoUri:     logoUri,
		},
		CreateTime:       nowTime,
		UpdateTime:       nowTime,
		UserFsId:         userFsId,
		DefaultKbSpaceId: defaultSpaceId,
	})
	if err != nil {
		return err
	}
	//设置密码
	err = user_dao.UserPasswdDao.Set(ctx, userId, passwd)
	if err != nil {
		return err
	}
	//设置secret
	secret := uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	err = user_dao.UserSecretDao.Insert(ctx, &user_dao.UserSecretDbItem{
		UserId: userId,
		Secret: secret,
	})
	if err != nil {
		return err
	}
	return nil
}
