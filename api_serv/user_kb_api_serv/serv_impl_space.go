package user_kb_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
)

func (apiImpl *UserKbApiImpl) CreateSpace(ctx context.Context, req *user_kb_api.CreateSpaceRequest) (*user_kb_api.CreateSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.CreateSpaceResponse{
			Code:   user_kb_api.CreateSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	spaceId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	err := user_kb_dao.UserKbSpaceInfoDao.Insert(ctx, &user_kb_dao.KbSpaceInfoDbItem{
		SpaceId: spaceId,
		BasicInfo: user_kb_dao.BasicKbSpaceInfoDbItem{
			SpaceName: req.BasicInfo.SpaceName,
		},
		CreateTime:  nowTime,
		UpdateTime:  nowTime,
		Default:     false,
		OwnerUserId: sessionItem.UserId,
		KbSpaceType: uint32(req.KbSpaceType),
		SshPubKey:   req.SshPubKey,
		DocCount:    0,
	})
	if err != nil {
		return nil, err
	}
	return &user_kb_api.CreateSpaceResponse{
		Code:    user_kb_api.CreateSpaceResponse_CODE_OK,
		SpaceId: spaceId,
	}, nil
}

func (apiImpl *UserKbApiImpl) UpdateSpace(ctx context.Context, req *user_kb_api.UpdateSpaceRequest) (*user_kb_api.UpdateSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.UpdateSpaceResponse{
			Code:   user_kb_api.UpdateSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.UpdateSpaceResponse{
			Code:   user_kb_api.UpdateSpaceResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	err = user_kb_dao.UserKbSpaceInfoDao.UpdateBasicInfo(ctx, sessionItem.UserId, req.SpaceId, &user_kb_dao.BasicKbSpaceInfoDbItem{
		SpaceName: req.BasicInfo.SpaceName,
	})
	if err != nil {
		return nil, err
	}
	return &user_kb_api.UpdateSpaceResponse{
		Code: user_kb_api.UpdateSpaceResponse_CODE_OK,
	}, nil
}

func (apiImpl *UserKbApiImpl) ListSpace(ctx context.Context, req *user_kb_api.ListSpaceRequest) (*user_kb_api.ListSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.ListSpaceResponse{
			Code:     user_kb_api.ListSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: []*user_kb_api.KbSpaceInfo{},
		}, nil
	}
	spaceItemList, err := user_kb_dao.UserKbSpaceInfoDao.List(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	infoList := []*user_kb_api.KbSpaceInfo{}
	for _, spaceItem := range spaceItemList {
		info := spaceItem.ToKbSpaceInfo()
		info.OwnerDisplayName = sessionItem.DisplayName
		infoList = append(infoList, info)
	}
	return &user_kb_api.ListSpaceResponse{
		Code:     user_kb_api.ListSpaceResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *UserKbApiImpl) GetSpace(ctx context.Context, req *user_kb_api.GetSpaceRequest) (*user_kb_api.GetSpaceResponse, error) {
	emptySpace := &user_kb_api.KbSpaceInfo{
		BasicInfo: &user_kb_api.BasicKbSpaceInfo{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.GetSpaceResponse{
			Code:   user_kb_api.GetSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptySpace,
		}, nil
	}
	spaceItem, err := user_kb_dao.UserKbSpaceInfoDao.Get(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return &user_kb_api.GetSpaceResponse{
			Code:   user_kb_api.GetSpaceResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
			Info:   emptySpace,
		}, nil
	}
	info := spaceItem.ToKbSpaceInfo()
	info.OwnerDisplayName = sessionItem.DisplayName
	return &user_kb_api.GetSpaceResponse{
		Code: user_kb_api.GetSpaceResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *UserKbApiImpl) RemoveSpace(ctx context.Context, req *user_kb_api.RemoveSpaceRequest) (*user_kb_api.RemoveSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.RemoveSpaceResponse{
			Code:   user_kb_api.RemoveSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	spaceItem, err := user_kb_dao.UserKbSpaceInfoDao.Get(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return &user_kb_api.RemoveSpaceResponse{
			Code:   user_kb_api.RemoveSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	if spaceItem.Default {
		return &user_kb_api.RemoveSpaceResponse{
			Code:   user_kb_api.RemoveSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "不能删除默认文档空间",
		}, nil
	}
	count, err := user_kb_dao.DocIndexInfoDao.CountBySpace(ctx, req.SpaceId)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &user_kb_api.RemoveSpaceResponse{
			Code:   user_kb_api.RemoveSpaceResponse_CODE_HAS_DOC,
			ErrMsg: "文档空间存在文档",
		}, nil
	}
	err = user_kb_dao.UserKbSpaceInfoDao.Remove(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return nil, err
	}
	return &user_kb_api.RemoveSpaceResponse{
		Code: user_kb_api.RemoveSpaceResponse_CODE_OK,
	}, nil
}
