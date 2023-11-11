package group_member_api_serv

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/group_member_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *GroupMemberApiImpl) GenInvite(ctx context.Context, req *group_member_api.GenInviteRequest) (*group_member_api.GenInviteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.GenInviteResponse{
			Code:   group_member_api.GenInviteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.GenInviteResponse{
			Code:   group_member_api.GenInviteResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.GenInviteResponse{
			Code:   group_member_api.GenInviteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanInvite) {
		return &group_member_api.GenInviteResponse{
			Code:   group_member_api.GenInviteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if req.Ttl < 1 {
		req.Ttl = 1
	}
	if req.Ttl > 24*30 {
		req.Ttl = 24 * 30
	}

	inviteCode := uniuri.NewLen(64)
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.InviteDao.Insert(sessCtx, &group_dao.InviteDbItem{
			InviteCode:   inviteCode,
			GroupId:      req.GroupId,
			CreateUserId: sessionItem.UserId,
			CreateTime:   time.Now().UnixNano() / 1e6,
			ExpireTime:   time.Now().Add(time.Duration(req.Ttl)*time.Hour).UnixNano() / 1e6,
		})
		if err != nil {
			return nil, err
		}
		return &group_member_api.GenInviteResponse{
			Code:       group_member_api.GenInviteResponse_CODE_OK,
			InviteCode: inviteCode,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.GenInviteResponse), nil
}

func (apiImpl *GroupMemberApiImpl) ListInvite(ctx context.Context, req *group_member_api.ListInviteRequest) (*group_member_api.ListInviteResponse, error) {
	emptyList := []*group_member_api.InviteInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.ListInviteResponse{
			Code:       group_member_api.ListInviteResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			InviteList: emptyList,
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.ListInviteResponse{
			Code:       group_member_api.ListInviteResponse_CODE_NO_GROUP,
			ErrMsg:     "兴趣组不存在",
			InviteList: emptyList,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.ListInviteResponse{
			Code:       group_member_api.ListInviteResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			InviteList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanInvite) {
		return &group_member_api.ListInviteResponse{
			Code:       group_member_api.ListInviteResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			InviteList: emptyList,
		}, nil
	}

	//清除过期的邀请
	err = group_dao.InviteDao.RemoveExpire(ctx, req.GroupId, time.Now().UnixNano()/1e6)
	if err != nil {
		return nil, err
	}

	count, err := group_dao.InviteDao.Count(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}
	inviteItemList, err := group_dao.InviteDao.List(ctx, req.GroupId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	//补全用户信息
	userIdList := []string{}
	for _, inviteItem := range inviteItemList {
		userIdList = append(userIdList, inviteItem.CreateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//生成结果
	inviteList := []*group_member_api.InviteInfo{}
	for _, inviteItem := range inviteItemList {
		invite := inviteItem.ToInviteInfo()
		userItem, ok := userItemMap[inviteItem.CreateUserId]
		if ok {
			invite.CreateDisplayName = userItem.BasicInfo.DisplayName
			invite.CreateLogoUri = userItem.BasicInfo.LogoUri
		}
		inviteList = append(inviteList, invite)
	}
	return &group_member_api.ListInviteResponse{
		Code:       group_member_api.ListInviteResponse_CODE_OK,
		TotalCount: count,
		InviteList: inviteList,
	}, nil
}

func (apiImpl *GroupMemberApiImpl) RemoveInvite(ctx context.Context, req *group_member_api.RemoveInviteRequest) (*group_member_api.RemoveInviteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.RemoveInviteResponse{
			Code:   group_member_api.RemoveInviteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.RemoveInviteResponse{
			Code:   group_member_api.RemoveInviteResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.RemoveInviteResponse{
			Code:   group_member_api.RemoveInviteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanInvite) {
		return &group_member_api.RemoveInviteResponse{
			Code:   group_member_api.RemoveInviteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := group_dao.InviteDao.Exist(ctx, req.GroupId, req.InviteCode)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_member_api.RemoveInviteResponse{
			Code: group_member_api.RemoveInviteResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.InviteDao.Remove(sessCtx, req.GroupId, req.InviteCode)
		if err != nil {
			return nil, err
		}
		return &group_member_api.RemoveInviteResponse{
			Code: group_member_api.RemoveInviteResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.RemoveInviteResponse), nil
}
