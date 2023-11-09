package group_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/proto-gen-go/group_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

type GroupApiImpl struct {
	group_api.UnimplementedGroupApiServer
}

func (apiImpl *GroupApiImpl) Create(ctx context.Context, req *group_api.CreateRequest) (*group_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_api.CreateResponse{
			Code:   group_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	fsId := uuid.NewString()
	groupId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
			FsId:      fsId,
			OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_GROUP),
			OwnerId:   groupId,
			Status:    fs_dao.FsStatusDbItem{},
		})
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.Insert(sessCtx, &group_dao.GroupInfoDbItem{
			GroupId:              groupId,
			GroupName:            req.GroupName,
			IconFileId:           "",
			GroupDesc:            req.GroupDesc,
			PubGroup:             false,
			FsId:                 fsId,
			ReadOnlyForNewMember: req.ReadOnlyForNewMember,
			MemberCount:          1,
			PostCount:            0,
			OwnerUserId:          sessionItem.UserId,
			CreateTime:           nowTime,
			UpdateTime:           nowTime,
			LastPostTime:         0,
		})
		if err != nil {
			return nil, err
		}
		err = group_dao.MemberDao.Insert(sessCtx, &group_dao.GroupMemberInfoDbItem{
			MemberUserId: sessionItem.UserId,
			GroupId:      groupId,
			Perm: group_dao.GroupMemberPermDbItem{
				CanInvite:        true,
				CanListMember:    true,
				CanRemoveMember:  true,
				CanUpdateMember:  true,
				CanAddPost:       true,
				CanUpdatePost:    true,
				CanRemovePost:    true,
				CanMarkEssence:   true,
				CanAddComment:    true,
				CanRemoveComment: true,
				CanUpdateComment: true,
			},
			JoinTime:     nowTime,
			LastViewTime: 0,
		})
		if err != nil {
			return nil, err
		}
		return &group_api.CreateResponse{
			Code:    group_api.CreateResponse_CODE_OK,
			GroupId: groupId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_api.CreateResponse), nil
}

func (apiImpl *GroupApiImpl) ListMy(ctx context.Context, req *group_api.ListMyRequest) (*group_api.ListMyResponse, error) {
	emptyList := []*group_api.GroupInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_api.ListMyResponse{
			Code:      group_api.ListMyResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			GroupList: emptyList,
		}, nil
	}

	groupIdList, err := group_dao.MemberDao.DistinctGroupId(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	groupItemList, err := group_dao.GroupInfoDao.ListById(ctx, groupIdList)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	userIdList := []string{}
	for _, groupItem := range groupItemList {
		userIdList = append(userIdList, groupItem.OwnerUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//列出成员信息
	memberItemList, err := group_dao.MemberDao.ListByGroupAndMember(ctx, groupIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	memberItemMap := map[string]*group_dao.GroupMemberInfoDbItem{}
	for _, memberItem := range memberItemList {
		memberItemMap[memberItem.GroupId] = memberItem
	}

	//生成结果
	groupList := []*group_api.GroupInfo{}
	for _, groupItem := range groupItemList {
		group := groupItem.ToGroupInfo()
		userItem, ok := userItemMap[groupItem.OwnerUserId]
		if ok {
			group.OwnerDisplayName = userItem.BasicInfo.DisplayName
			group.OwnerLogoUri = userItem.BasicInfo.LogoUri
		}
		canInvite := false
		canListMember := false
		canRemoveMember := false
		canUpdateMember := false
		canAddPost := false
		canUpdateGroup := false
		canRemoveGroup := false
		if groupItem.OwnerUserId == sessionItem.UserId {
			canInvite = false
			canListMember = false
			canRemoveMember = false
			canUpdateMember = false
			canAddPost = false
			canUpdateGroup = false
			canRemoveGroup = false
		} else {
			memberItem, ok := memberItemMap[groupItem.GroupId]
			if ok {
				canInvite = memberItem.Perm.CanInvite
				canListMember = memberItem.Perm.CanListMember
				canRemoveMember = memberItem.Perm.CanRemoveMember
				canUpdateMember = memberItem.Perm.CanUpdateMember
				canAddPost = memberItem.Perm.CanAddPost
			}
		}
		group.UserPerm = &group_api.UserPerm{
			CanInvite:       canInvite,
			CanListMember:   canListMember,
			CanRemoveMember: canRemoveMember,
			CanUpdateMember: canUpdateMember,
			CanAddPost:      canAddPost,
			CanUpdateGroup:  canUpdateGroup,
			CanRemoveGroup:  canRemoveGroup,
		}
		groupList = append(groupList, group)
	}

	return &group_api.ListMyResponse{
		Code:      group_api.ListMyResponse_CODE_OK,
		GroupList: groupList,
	}, nil
}

func (apiImpl *GroupApiImpl) ListPub(ctx context.Context, req *group_api.ListPubRequest) (*group_api.ListPubResponse, error) {
	emptyList := []*group_api.GroupInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_api.ListPubResponse{
			Code:      group_api.ListPubResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			GroupList: emptyList,
		}, nil
	}

	count, err := group_dao.GroupInfoDao.CountByAdmin(ctx, true, false, "")
	if err != nil {
		return nil, err
	}
	groupItemList, err := group_dao.GroupInfoDao.ListByAdmin(ctx, true, false, "", int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	userIdList := []string{}
	for _, groupItem := range groupItemList {
		userIdList = append(userIdList, groupItem.OwnerUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//列出成员信息
	groupIdList := []string{}
	for _, groupItem := range groupItemList {
		groupIdList = append(groupIdList, groupItem.GroupId)
	}
	memberItemList, err := group_dao.MemberDao.ListByGroupAndMember(ctx, groupIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	memberItemMap := map[string]*group_dao.GroupMemberInfoDbItem{}
	for _, memberItem := range memberItemList {
		memberItemMap[memberItem.GroupId] = memberItem
	}

	//生成结果
	groupList := []*group_api.GroupInfo{}
	for _, groupItem := range groupItemList {
		group := groupItem.ToGroupInfo()
		userItem, ok := userItemMap[groupItem.OwnerUserId]
		if ok {
			group.OwnerDisplayName = userItem.BasicInfo.DisplayName
			group.OwnerLogoUri = userItem.BasicInfo.LogoUri
		}
		canInvite := false
		canListMember := false
		canRemoveMember := false
		canUpdateMember := false
		canAddPost := false
		canUpdateGroup := false
		canRemoveGroup := false
		if groupItem.OwnerUserId == sessionItem.UserId {
			canInvite = false
			canListMember = false
			canRemoveMember = false
			canUpdateMember = false
			canAddPost = false
			canUpdateGroup = false
			canRemoveGroup = false
		} else {
			memberItem, ok := memberItemMap[groupItem.GroupId]
			if ok {
				canInvite = memberItem.Perm.CanInvite
				canListMember = memberItem.Perm.CanListMember
				canRemoveMember = memberItem.Perm.CanRemoveMember
				canUpdateMember = memberItem.Perm.CanUpdateMember
				canAddPost = memberItem.Perm.CanAddPost
			}
		}
		group.UserPerm = &group_api.UserPerm{
			CanInvite:       canInvite,
			CanListMember:   canListMember,
			CanRemoveMember: canRemoveMember,
			CanUpdateMember: canUpdateMember,
			CanAddPost:      canAddPost,
			CanUpdateGroup:  canUpdateGroup,
			CanRemoveGroup:  canRemoveGroup,
		}
		groupList = append(groupList, group)
	}

	return &group_api.ListPubResponse{
		Code:       group_api.ListPubResponse_CODE_OK,
		TotalCount: count,
		GroupList:  groupList,
	}, nil
}

func (apiImpl *GroupApiImpl) Update(ctx context.Context, req *group_api.UpdateRequest) (*group_api.UpdateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_api.UpdateResponse{
			Code:   group_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	groupItem, err := group_dao.GroupInfoDao.Get(ctx, req.GroupId)
	if err != nil {
		return &group_api.UpdateResponse{
			Code:   group_api.UpdateResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	}
	if groupItem.OwnerUserId != sessionItem.UserId {
		return &group_api.UpdateResponse{
			Code:   group_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.GroupInfoDao.UpdateInfo(sessCtx, req.GroupId, req.GroupName, req.IconFileId, req.GroupDesc, req.ReadOnlyForNewMember, nowTime)
		if err != nil {
			return nil, err
		}
		return &group_api.UpdateResponse{
			Code: group_api.UpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_api.UpdateResponse), nil
}

func (apiImpl *GroupApiImpl) Remove(ctx context.Context, req *group_api.RemoveRequest) (*group_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_api.RemoveResponse{
			Code:   group_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	groupItem, err := group_dao.GroupInfoDao.Get(ctx, req.GroupId)
	if err != nil {
		return &group_api.RemoveResponse{
			Code:   group_api.RemoveResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	}
	if groupItem.OwnerUserId != sessionItem.UserId {
		return &group_api.RemoveResponse{
			Code:   group_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.MemberDao.RemoveByGroup(sessCtx, req.GroupId)
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.ClearOwner(sessCtx, req.GroupId)
		if err != nil {
			return nil, err
		}
		return &group_api.RemoveResponse{
			Code: group_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_api.RemoveResponse), nil
}

func (apiImpl *GroupApiImpl) ChangeOwner(ctx context.Context, req *group_api.ChangeOwnerRequest) (*group_api.ChangeOwnerResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_api.ChangeOwnerResponse{
			Code:   group_api.ChangeOwnerResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	groupItem, err := group_dao.GroupInfoDao.Get(ctx, req.GroupId)
	if err != nil {
		return &group_api.ChangeOwnerResponse{
			Code:   group_api.ChangeOwnerResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	}
	if groupItem.OwnerUserId != sessionItem.UserId {
		return &group_api.ChangeOwnerResponse{
			Code:   group_api.ChangeOwnerResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查目标成员是否存在
	exist, err := group_dao.MemberDao.Exist(ctx, req.GroupId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_api.ChangeOwnerResponse{
			Code:   group_api.ChangeOwnerResponse_CODE_NO_MEMBER,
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
			CanInvite:        true,
			CanListMember:    true,
			CanRemoveMember:  true,
			CanUpdateMember:  true,
			CanAddPost:       true,
			CanUpdatePost:    true,
			CanRemovePost:    true,
			CanMarkEssence:   true,
			CanAddComment:    true,
			CanRemoveComment: true,
			CanUpdateComment: true,
		})
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdateOwner(sessCtx, req.GroupId, req.MemberUserId)
		if err != nil {
			return nil, err
		}
		return &group_api.ChangeOwnerResponse{
			Code: group_api.ChangeOwnerResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*group_api.ChangeOwnerResponse), nil
}
