package group_post_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/group_post_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *GroupPostApiImpl) AddPost(ctx context.Context, req *group_post_api.AddPostRequest) (*group_post_api.AddPostResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.AddPostResponse{
			Code:   group_post_api.AddPostResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.AddPostResponse{
			Code:   group_post_api.AddPostResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.AddPostResponse{
			Code:   group_post_api.AddPostResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanAddPost) {
		return &group_post_api.AddPostResponse{
			Code:   group_post_api.AddPostResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	postId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.PostDao.Insert(sessCtx, &group_dao.PostKeyInfoDbItem{
			PostId:       postId,
			GroupId:      req.GroupId,
			Title:        req.Title,
			TagList:      req.TagList,
			Essence:      false,
			CommentCount: 0,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = group_dao.PostContentDao.Insert(sessCtx, &group_dao.PostContentDbItem{
			PostId:  postId,
			Content: req.Content,
		})
		if err != nil {
			return nil, err
		}
		count, err := group_dao.PostDao.Count(sessCtx, req.GroupId, &group_post_api.ListPostParam{})
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdatePostCount(sessCtx, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdateLastPostTime(sessCtx, req.GroupId, nowTime)
		if err != nil {
			return nil, err
		}
		return &group_post_api.AddPostResponse{
			Code:   group_post_api.AddPostResponse_CODE_OK,
			PostId: postId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.AddPostResponse), nil
}

func (apiImpl *GroupPostApiImpl) UpdatePostContent(ctx context.Context, req *group_post_api.UpdatePostContentRequest) (*group_post_api.UpdatePostContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.UpdatePostContentResponse{
			Code:   group_post_api.UpdatePostContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.UpdatePostContentResponse{
			Code:   group_post_api.UpdatePostContentResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.UpdatePostContentResponse{
			Code:   group_post_api.UpdatePostContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	postKeyItem, err := group_dao.PostDao.Get(ctx, req.PostId, req.GroupId)
	if err != nil {
		return &group_post_api.UpdatePostContentResponse{
			Code:   group_post_api.UpdatePostContentResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanUpdatePost || postKeyItem.CreateUserId == sessionItem.UserId) {
		return &group_post_api.UpdatePostContentResponse{
			Code:   group_post_api.UpdatePostContentResponse_CODE_NO_PERMISSION,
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
		err = group_dao.PostDao.UpdateTitle(sessCtx, req.PostId, req.GroupId, req.Title, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		err = group_dao.PostContentDao.Update(sessCtx, req.PostId, req.Content)
		if err != nil {
			return nil, err
		}
		if groupItem.PubGroup {
			err = group_dao.RecommendAuditDao.Remove(sessCtx, req.GroupId, req.PostId)
			if err != nil {
				return nil, err
			}
			err = group_dao.RecommendDao.Remove(sessCtx, req.GroupId, req.PostId)
			if err != nil {
				return nil, err
			}
		}
		return &group_post_api.UpdatePostContentResponse{
			Code: group_post_api.UpdatePostContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.UpdatePostContentResponse), nil
}

func (apiImpl *GroupPostApiImpl) UpdatePostTag(ctx context.Context, req *group_post_api.UpdatePostTagRequest) (*group_post_api.UpdatePostTagResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.UpdatePostTagResponse{
			Code:   group_post_api.UpdatePostTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.UpdatePostTagResponse{
			Code:   group_post_api.UpdatePostTagResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.UpdatePostTagResponse{
			Code:   group_post_api.UpdatePostTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	postKeyItem, err := group_dao.PostDao.Get(ctx, req.PostId, req.GroupId)
	if err != nil {
		return &group_post_api.UpdatePostTagResponse{
			Code:   group_post_api.UpdatePostTagResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanUpdatePost || postKeyItem.CreateUserId == sessionItem.UserId) {
		return &group_post_api.UpdatePostTagResponse{
			Code:   group_post_api.UpdatePostTagResponse_CODE_NO_PERMISSION,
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
		err = group_dao.PostDao.UpdateTagList(sessCtx, req.PostId, req.GroupId, req.TagList, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &group_post_api.UpdatePostTagResponse{
			Code: group_post_api.UpdatePostTagResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.UpdatePostTagResponse), nil
}

func (apiImpl *GroupPostApiImpl) UpdatePostEssence(ctx context.Context, req *group_post_api.UpdatePostEssenceRequest) (*group_post_api.UpdatePostEssenceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.UpdatePostEssenceResponse{
			Code:   group_post_api.UpdatePostEssenceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.UpdatePostEssenceResponse{
			Code:   group_post_api.UpdatePostEssenceResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.UpdatePostEssenceResponse{
			Code:   group_post_api.UpdatePostEssenceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	postKeyItem, err := group_dao.PostDao.Get(ctx, req.PostId, req.GroupId)
	if err != nil {
		return &group_post_api.UpdatePostEssenceResponse{
			Code:   group_post_api.UpdatePostEssenceResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanMarkEssence || postKeyItem.CreateUserId == sessionItem.UserId) {
		return &group_post_api.UpdatePostEssenceResponse{
			Code:   group_post_api.UpdatePostEssenceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.PostDao.UpdateEssence(sessCtx, req.PostId, req.GroupId, req.Essence)
		if err != nil {
			return nil, err
		}
		return &group_post_api.UpdatePostEssenceResponse{
			Code: group_post_api.UpdatePostEssenceResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.UpdatePostEssenceResponse), nil
}

func (apiImpl *GroupPostApiImpl) RemovePost(ctx context.Context, req *group_post_api.RemovePostRequest) (*group_post_api.RemovePostResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.RemovePostResponse{
			Code:   group_post_api.RemovePostResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.RemovePostResponse{
			Code:   group_post_api.RemovePostResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.RemovePostResponse{
			Code:   group_post_api.RemovePostResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	postKeyItem, err := group_dao.PostDao.Get(ctx, req.PostId, req.GroupId)
	if err != nil {
		return &group_post_api.RemovePostResponse{
			Code:   group_post_api.RemovePostResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanRemovePost || postKeyItem.CreateUserId == sessionItem.UserId) {
		return &group_post_api.RemovePostResponse{
			Code:   group_post_api.RemovePostResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.CommentDao.RemoveByPost(sessCtx, req.PostId)
		if err != nil {
			return nil, err
		}
		err = group_dao.PostDao.Remove(sessCtx, req.PostId, req.GroupId)
		if err != nil {
			return nil, err
		}
		err = group_dao.PostContentDao.Remove(sessCtx, req.PostId)
		if err != nil {
			return nil, err
		}
		count, err := group_dao.PostDao.Count(sessCtx, req.GroupId, &group_post_api.ListPostParam{})
		if err != nil {
			return nil, err
		}
		err = group_dao.GroupInfoDao.UpdatePostCount(sessCtx, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		if groupItem.PubGroup {
			err = group_dao.RecommendAuditDao.Remove(sessCtx, req.GroupId, req.PostId)
			if err != nil {
				return nil, err
			}
			err = group_dao.RecommendDao.Remove(sessCtx, req.GroupId, req.PostId)
			if err != nil {
				return nil, err
			}
		}
		return &group_post_api.RemovePostResponse{
			Code: group_post_api.RemovePostResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.RemovePostResponse), nil
}

func (apiImpl *GroupPostApiImpl) ListPostKey(ctx context.Context, req *group_post_api.ListPostKeyRequest) (*group_post_api.ListPostKeyResponse, error) {
	emptyList := []*group_post_api.PostKeyInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.ListPostKeyResponse{
			Code:        group_post_api.ListPostKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			PostKeyList: emptyList,
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.ListPostKeyResponse{
			Code:        group_post_api.ListPostKeyResponse_CODE_NO_GROUP,
			ErrMsg:      "兴趣组不存在",
			PostKeyList: emptyList,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.ListPostKeyResponse{
			Code:        group_post_api.ListPostKeyResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			PostKeyList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := group_dao.PostDao.Count(ctx, req.GroupId, req.ListParam)
	if err != nil {
		return nil, err
	}
	postKeyItemList, err := group_dao.PostDao.List(ctx, req.GroupId, req.ListParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	//更新访问时间
	if groupItem.LastPostTime > memberItem.LastViewTime {
		err = group_dao.MemberDao.UpdateLastViewTime(ctx, req.GroupId, sessionItem.UserId, time.Now().UnixNano()/1e6)
		if err != nil {
			return nil, err
		}
	}

	auditStateMap := map[string]group_post_api.POST_AUDIT_STATE{}
	if groupItem.PubGroup {
		postIdList := []string{}
		for _, postKeyItem := range postKeyItemList {
			postIdList = append(postIdList, postKeyItem.PostId)
		}
		auditItemList, err := group_dao.RecommendAuditDao.ListById(ctx, postIdList)
		if err != nil {
			return nil, err
		}
		for _, auditItem := range auditItemList {
			auditStateMap[auditItem.PostId] = group_post_api.POST_AUDIT_STATE(auditItem.AuditState)
		}
	}

	//补全用户信息
	userIdList := []string{}
	for _, postKeyItem := range postKeyItemList {
		userIdList = append(userIdList, postKeyItem.CreateUserId)
		userIdList = append(userIdList, postKeyItem.UpdateUserId)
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
	postKeyList := []*group_post_api.PostKeyInfo{}
	for _, postKeyItem := range postKeyItemList {
		postKey := postKeyItem.ToPostKeyInfo()
		postKey.GroupName = groupItem.GroupName
		postKey.AuditState = auditStateMap[postKey.PostId]
		createUser, ok := userItemMap[postKeyItem.CreateUserId]
		if ok {
			postKey.CreateDisplayName = createUser.BasicInfo.DisplayName
			postKey.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[postKeyItem.UpdateUserId]
		if ok {
			postKey.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			postKey.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		canUpdatePost := false
		canRemovePost := false
		canMarkEssence := false
		canAddComment := false
		if sessionItem.UserId == groupItem.OwnerUserId {
			canUpdatePost = true
			canRemovePost = true
			canMarkEssence = true
			canAddComment = true
		} else if sessionItem.UserId == postKey.CreateUserId {
			canUpdatePost = true
			canRemovePost = true
			canMarkEssence = memberItem.Perm.CanMarkEssence
			canAddComment = memberItem.Perm.CanAddComment
		} else {
			canUpdatePost = memberItem.Perm.CanUpdatePost
			canRemovePost = memberItem.Perm.CanRemovePost
			canMarkEssence = memberItem.Perm.CanMarkEssence
			canAddComment = memberItem.Perm.CanAddComment
		}
		postKey.UserPerm = &group_post_api.UserPostPerm{
			CanUpdatePost:  canUpdatePost,
			CanRemovePost:  canRemovePost,
			CanMarkEssence: canMarkEssence,
			CanAddComment:  canAddComment,
		}
		postKeyList = append(postKeyList, postKey)
	}

	return &group_post_api.ListPostKeyResponse{
		Code:        group_post_api.ListPostKeyResponse_CODE_OK,
		TotalCount:  count,
		PostKeyList: postKeyList,
	}, nil
}

func (apiImpl *GroupPostApiImpl) GetPostKey(ctx context.Context, req *group_post_api.GetPostKeyRequest) (*group_post_api.GetPostKeyResponse, error) {
	emptyPostKey := &group_post_api.PostKeyInfo{
		TagList:  []string{},
		UserPerm: &group_post_api.UserPostPerm{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.GetPostKeyResponse{
			Code:    group_post_api.GetPostKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:  "会话不存在",
			PostKey: emptyPostKey,
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.GetPostKeyResponse{
			Code:    group_post_api.GetPostKeyResponse_CODE_NO_GROUP,
			ErrMsg:  "兴趣组不存在",
			PostKey: emptyPostKey,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.GetPostKeyResponse{
			Code:    group_post_api.GetPostKeyResponse_CODE_NO_PERMISSION,
			ErrMsg:  "没有权限",
			PostKey: emptyPostKey,
		}, nil
	} else if err != nil {
		return nil, err
	}

	postKeyItem, err := group_dao.PostDao.Get(ctx, req.PostId, req.GroupId)
	if err != nil {
		return &group_post_api.GetPostKeyResponse{
			Code:    group_post_api.GetPostKeyResponse_CODE_NO_POST,
			ErrMsg:  "帖子不存在",
			PostKey: emptyPostKey,
		}, nil
	}

	auditStateMap := map[string]group_post_api.POST_AUDIT_STATE{}
	if groupItem.PubGroup {
		auditItemList, err := group_dao.RecommendAuditDao.ListById(ctx, []string{req.PostId})
		if err != nil {
			return nil, err
		}
		for _, auditItem := range auditItemList {
			auditStateMap[auditItem.PostId] = group_post_api.POST_AUDIT_STATE(auditItem.AuditState)
		}
	}

	//补全用户信息
	userIdList := []string{postKeyItem.CreateUserId, postKeyItem.UpdateUserId}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//生成结果
	postKey := postKeyItem.ToPostKeyInfo()
	postKey.GroupName = groupItem.GroupName
	postKey.AuditState = auditStateMap[postKeyItem.PostId]
	createUser, ok := userItemMap[postKeyItem.CreateUserId]
	if ok {
		postKey.CreateDisplayName = createUser.BasicInfo.DisplayName
		postKey.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[postKeyItem.UpdateUserId]
	if ok {
		postKey.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		postKey.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}

	canUpdatePost := false
	canRemovePost := false
	canMarkEssence := false
	canAddComment := false
	if sessionItem.UserId == groupItem.OwnerUserId {
		canUpdatePost = true
		canRemovePost = true
		canMarkEssence = true
		canAddComment = true
	} else if sessionItem.UserId == postKey.CreateUserId {
		canUpdatePost = true
		canRemovePost = true
		canMarkEssence = memberItem.Perm.CanMarkEssence
		canAddComment = memberItem.Perm.CanAddComment
	} else {
		canUpdatePost = memberItem.Perm.CanUpdatePost
		canRemovePost = memberItem.Perm.CanRemovePost
		canMarkEssence = memberItem.Perm.CanMarkEssence
		canAddComment = memberItem.Perm.CanAddComment
	}

	postKey.UserPerm = &group_post_api.UserPostPerm{
		CanUpdatePost:  canUpdatePost,
		CanRemovePost:  canRemovePost,
		CanMarkEssence: canMarkEssence,
		CanAddComment:  canAddComment,
	}

	return &group_post_api.GetPostKeyResponse{
		Code:    group_post_api.GetPostKeyResponse_CODE_OK,
		PostKey: postKey,
	}, nil
}

func (apiImpl *GroupPostApiImpl) GetPostContent(ctx context.Context, req *group_post_api.GetPostContentRequest) (*group_post_api.GetPostContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.GetPostContentResponse{
			Code:   group_post_api.GetPostContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.GetPostContentResponse{
			Code:   group_post_api.GetPostContentResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.GetPostContentResponse{
			Code:   group_post_api.GetPostContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	contentItem, err := group_dao.PostContentDao.Get(ctx, req.PostId)
	if err != nil {
		return &group_post_api.GetPostContentResponse{
			Code:   group_post_api.GetPostContentResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	return &group_post_api.GetPostContentResponse{
		Code:    group_post_api.GetPostContentResponse_CODE_OK,
		Content: contentItem.Content,
	}, nil
}
