package group_member_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/group_member_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *GroupMemberApiImpl) Join(ctx context.Context, req *group_member_api.JoinRequest) (*group_member_api.JoinResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.JoinResponse{
			Code:   group_member_api.JoinResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	inviteItem, err := group_dao.InviteDao.Get(ctx, req.InviteCode)
	if err != nil {
		return &group_member_api.JoinResponse{
			Code:   group_member_api.JoinResponse_CODE_WRONG_INVITE_CODE,
			ErrMsg: "错误的邀请码",
		}, nil
	}
	if inviteItem.ExpireTime < (time.Now().UnixNano() / 1e6) {
		return &group_member_api.JoinResponse{
			Code:   group_member_api.JoinResponse_CODE_WRONG_INVITE_CODE,
			ErrMsg: "错误的邀请码",
		}, nil
	}

	groupItem, err := group_dao.GroupInfoDao.Get(ctx, inviteItem.GroupId)
	if err != nil {
		return &group_member_api.JoinResponse{
			Code:   group_member_api.JoinResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	}

	exist, err := group_dao.MemberDao.Exist(ctx, inviteItem.GroupId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &group_member_api.JoinResponse{
			Code: group_member_api.JoinResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.MemberDao.Insert(sessCtx, &group_dao.GroupMemberInfoDbItem{
			MemberUserId: sessionItem.UserId,
			GroupId:      inviteItem.GroupId,
			Perm: group_dao.GroupMemberPermDbItem{
				CanInvite:        false,
				CanListMember:    false,
				CanRemoveMember:  false,
				CanUpdateMember:  false,
				CanAddPost:       groupItem.CanAddPostForNew,
				CanUpdatePost:    false,
				CanRemovePost:    false,
				CanMarkEssence:   false,
				CanAddComment:    groupItem.CanAddCommentForNew,
				CanRemoveComment: false,
				CanUpdateComment: false,
			},
			JoinTime:     nowTime,
			LastViewTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		count, err := group_dao.MemberDao.CountByGroup(sessCtx, inviteItem.GroupId)
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdateMemberCount(sessCtx, inviteItem.GroupId, count)
		if err != nil {
			return nil, err
		}
		return &group_member_api.JoinResponse{
			Code: group_member_api.JoinResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.JoinResponse), nil
}

func (apiImpl *GroupMemberApiImpl) JoinPub(ctx context.Context, req *group_member_api.JoinPubRequest) (*group_member_api.JoinPubResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.JoinPubResponse{
			Code:   group_member_api.JoinPubResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	exist, err := group_dao.MemberDao.Exist(ctx, req.GroupId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &group_member_api.JoinPubResponse{
			Code: group_member_api.JoinPubResponse_CODE_OK,
		}, nil
	}

	groupItem, err := group_dao.GroupInfoDao.Get(ctx, req.GroupId)
	if err != nil {
		return &group_member_api.JoinPubResponse{
			Code:   group_member_api.JoinPubResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	}

	if !groupItem.PubGroup {
		return &group_member_api.JoinPubResponse{
			Code:   group_member_api.JoinPubResponse_CODE_NOT_ALLOW,
			ErrMsg: "非公开兴趣组",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.MemberDao.Insert(sessCtx, &group_dao.GroupMemberInfoDbItem{
			MemberUserId: sessionItem.UserId,
			GroupId:      req.GroupId,
			Perm: group_dao.GroupMemberPermDbItem{
				CanInvite:        false,
				CanListMember:    false,
				CanRemoveMember:  false,
				CanUpdateMember:  false,
				CanAddPost:       groupItem.CanAddPostForNew,
				CanUpdatePost:    false,
				CanRemovePost:    false,
				CanMarkEssence:   false,
				CanAddComment:    groupItem.CanAddCommentForNew,
				CanRemoveComment: false,
				CanUpdateComment: false,
			},
			JoinTime:     nowTime,
			LastViewTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		count, err := group_dao.MemberDao.CountByGroup(sessCtx, req.GroupId)
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdateMemberCount(sessCtx, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		return &group_member_api.JoinPubResponse{
			Code: group_member_api.JoinPubResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.JoinPubResponse), nil

}

func (apiImpl *GroupMemberApiImpl) Leave(ctx context.Context, req *group_member_api.LeaveRequest) (*group_member_api.LeaveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.LeaveResponse{
			Code:   group_member_api.LeaveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	groupItem, err := group_dao.GroupInfoDao.Get(ctx, req.GroupId)
	if err != nil {
		return &group_member_api.LeaveResponse{
			Code:   group_member_api.LeaveResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	}
	if groupItem.OwnerUserId == sessionItem.UserId {
		return &group_member_api.LeaveResponse{
			Code:   group_member_api.LeaveResponse_CODE_NOT_ALLOW,
			ErrMsg: "超级管理员不能退出兴趣组",
		}, nil
	}

	exist, err := group_dao.MemberDao.Exist(ctx, req.GroupId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_member_api.LeaveResponse{
			Code: group_member_api.LeaveResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.MemberDao.Remove(sessCtx, req.GroupId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		count, err := group_dao.MemberDao.CountByGroup(sessCtx, req.GroupId)
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdateMemberCount(sessCtx, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		return &group_member_api.LeaveResponse{
			Code: group_member_api.LeaveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.LeaveResponse), nil
}

func (apiImpl *GroupMemberApiImpl) RemoveMember(ctx context.Context, req *group_member_api.RemoveMemberRequest) (*group_member_api.RemoveMemberResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.RemoveMemberResponse{
			Code:   group_member_api.RemoveMemberResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.RemoveMemberResponse{
			Code:   group_member_api.RemoveMemberResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.RemoveMemberResponse{
			Code:   group_member_api.RemoveMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanRemoveMember) {
		return &group_member_api.RemoveMemberResponse{
			Code:   group_member_api.RemoveMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := group_dao.MemberDao.Exist(ctx, req.GroupId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_member_api.RemoveMemberResponse{
			Code: group_member_api.RemoveMemberResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.MemberDao.Remove(sessCtx, req.GroupId, req.MemberUserId)
		if err != nil {
			return nil, err
		}
		count, err := group_dao.MemberDao.CountByGroup(sessCtx, req.GroupId)
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdateMemberCount(sessCtx, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		return &group_member_api.RemoveMemberResponse{
			Code: group_member_api.RemoveMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.RemoveMemberResponse), nil
}

func (apiImpl *GroupMemberApiImpl) ListMember(ctx context.Context, req *group_member_api.ListMemberRequest) (*group_member_api.ListMemberResponse, error) {
	emptyList := []*group_member_api.GroupMemberInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.ListMemberResponse{
			Code:       group_member_api.ListMemberResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			MemberList: emptyList,
		}, nil
	}

	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.ListMemberResponse{
			Code:       group_member_api.ListMemberResponse_CODE_NO_GROUP,
			ErrMsg:     "兴趣组不存在",
			MemberList: emptyList,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.ListMemberResponse{
			Code:       group_member_api.ListMemberResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			MemberList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanListMember) {
		return &group_member_api.ListMemberResponse{
			Code:       group_member_api.ListMemberResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			MemberList: emptyList,
		}, nil
	}

	count, err := group_dao.MemberDao.CountByGroup(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}
	memberItemList, err := group_dao.MemberDao.ListByGroup(ctx, req.GroupId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	//补充成员信息
	userIdList := []string{}
	for _, memberItem := range memberItemList {
		userIdList = append(userIdList, memberItem.MemberUserId)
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
	memberList := []*group_member_api.GroupMemberInfo{}
	for _, memberItem := range memberItemList {
		member := memberItem.ToGroupMemberInfo()
		userItem, ok := userItemMap[memberItem.MemberUserId]
		if ok {
			member.MemberDisplayName = userItem.BasicInfo.DisplayName
			member.MemberLogoUri = userItem.BasicInfo.LogoUri
		}
		memberList = append(memberList, member)
	}

	return &group_member_api.ListMemberResponse{
		Code:       group_member_api.ListMemberResponse_CODE_OK,
		TotalCount: count,
		MemberList: memberList,
	}, nil
}

func (apiImpl *GroupMemberApiImpl) GetMember(ctx context.Context, req *group_member_api.GetMemberRequest) (*group_member_api.GetMemberResponse, error) {
	emptyMember := &group_member_api.GroupMemberInfo{
		Perm: &group_member_api.GroupMemberPerm{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.GetMemberResponse{
			Code:   group_member_api.GetMemberResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Member: emptyMember,
		}, nil
	}

	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.GetMemberResponse{
			Code:   group_member_api.GetMemberResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
			Member: emptyMember,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.GetMemberResponse{
			Code:   group_member_api.GetMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Member: emptyMember,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanListMember) {
		return &group_member_api.GetMemberResponse{
			Code:   group_member_api.GetMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Member: emptyMember,
		}, nil
	}

	targetMemberItem, err := group_dao.MemberDao.Get(ctx, req.GroupId, req.MemberUserId)
	if err != nil {
		return &group_member_api.GetMemberResponse{
			Code:   group_member_api.GetMemberResponse_CODE_NO_MEMBER,
			ErrMsg: "目标成员不存在",
			Member: emptyMember,
		}, nil
	}

	//补充成员信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{req.MemberUserId})
	if err != nil {
		return nil, err
	}

	//生成结果
	member := targetMemberItem.ToGroupMemberInfo()
	if len(userItemList) > 0 {
		member.MemberDisplayName = userItemList[0].BasicInfo.DisplayName
		member.MemberLogoUri = userItemList[0].BasicInfo.LogoUri
	}

	return &group_member_api.GetMemberResponse{
		Code:   group_member_api.GetMemberResponse_CODE_OK,
		Member: member,
	}, nil
}

func (apiImpl *GroupMemberApiImpl) UpdateMember(ctx context.Context, req *group_member_api.UpdateMemberRequest) (*group_member_api.UpdateMemberResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_member_api.UpdateMemberResponse{
			Code:   group_member_api.UpdateMemberResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_member_api.UpdateMemberResponse{
			Code:   group_member_api.UpdateMemberResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_member_api.UpdateMemberResponse{
			Code:   group_member_api.UpdateMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanUpdateMember) {
		return &group_member_api.UpdateMemberResponse{
			Code:   group_member_api.UpdateMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if req.MemberUserId == groupItem.OwnerUserId { //不能更新超级管理员权限
		return &group_member_api.UpdateMemberResponse{
			Code:   group_member_api.UpdateMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := group_dao.MemberDao.Exist(ctx, req.GroupId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_member_api.UpdateMemberResponse{
			Code:   group_member_api.UpdateMemberResponse_CODE_NO_MEMBER,
			ErrMsg: "目标成员不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.MemberDao.UpdatePerm(sessCtx, req.GroupId, req.MemberUserId, &group_dao.GroupMemberPermDbItem{
			CanInvite:        req.Perm.CanInvite,
			CanListMember:    req.Perm.CanListMember,
			CanRemoveMember:  req.Perm.CanRemoveMember,
			CanUpdateMember:  req.Perm.CanUpdateMember,
			CanAddPost:       req.Perm.CanAddPost,
			CanUpdatePost:    req.Perm.CanUpdatePost,
			CanRemovePost:    req.Perm.CanRemovePost,
			CanMarkEssence:   req.Perm.CanMarkEssence,
			CanAddComment:    req.Perm.CanAddComment,
			CanRemoveComment: req.Perm.CanRemoveComment,
			CanUpdateComment: req.Perm.CanUpdateComment,
		})
		if err != nil {
			return nil, err
		}
		return &group_member_api.UpdateMemberResponse{
			Code: group_member_api.UpdateMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_member_api.UpdateMemberResponse), nil
}
