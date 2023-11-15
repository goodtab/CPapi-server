package group_post_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/group_post_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *GroupPostApiImpl) ListRecommendPostKey(ctx context.Context, req *group_post_api.ListRecommendPostKeyRequest) (*group_post_api.ListRecommendPostKeyResponse, error) {
	emptyList := []*group_post_api.PostKeyInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.ListRecommendPostKeyResponse{
			Code:        group_post_api.ListRecommendPostKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			PostKeyList: emptyList,
		}, nil
	}

	count, err := group_dao.RecommendDao.Count(ctx)
	if err != nil {
		return nil, err
	}
	recommendItemList, err := group_dao.RecommendDao.List(ctx, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	postIdList := []string{}
	groupIdList := []string{}
	for _, recommendItem := range recommendItemList {
		postIdList = append(postIdList, recommendItem.PostId)
		groupIdList = append(groupIdList, recommendItem.GroupId)
	}

	//获取兴趣组信息
	groupItemList, err := group_dao.GroupInfoDao.ListById(ctx, groupIdList)
	if err != nil {
		return nil, err
	}
	groupNameMap := map[string]string{}
	for _, groupItem := range groupItemList {
		groupNameMap[groupItem.GroupId] = groupItem.GroupName
	}

	postKeyItemList, err := group_dao.PostDao.ListById(ctx, postIdList)
	if err != nil {
		return nil, err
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
		postKey.GroupName = groupNameMap[postKeyItem.GroupId]
		postKey.AuditState = group_post_api.POST_AUDIT_STATE_POST_AUDIT_AGREE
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
		postKey.UserPerm = &group_post_api.UserPostPerm{} //不计算用户权限
		postKeyList = append(postKeyList, postKey)
	}

	return &group_post_api.ListRecommendPostKeyResponse{
		Code:        group_post_api.ListRecommendPostKeyResponse_CODE_OK,
		TotalCount:  count,
		PostKeyList: postKeyList,
	}, nil
}

func (apiImpl *GroupPostApiImpl) ApplyRecommend(ctx context.Context, req *group_post_api.ApplyRecommendRequest) (*group_post_api.ApplyRecommendResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, _, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !groupItem.PubGroup {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_NOT_ALLOW,
			ErrMsg: "非公共兴趣组",
		}, nil
	}

	if sessionItem.UserId != groupItem.OwnerUserId {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := group_dao.PostDao.Exist(ctx, req.PostId, req.GroupId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	exist, err = group_dao.RecommendAuditDao.Exist(ctx, req.GroupId, req.PostId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &group_post_api.ApplyRecommendResponse{
			Code:   group_post_api.ApplyRecommendResponse_CODE_NOT_ALLOW,
			ErrMsg: "已申请",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.RecommendAuditDao.Insert(sessCtx, &group_dao.RecommendAuditDbItem{
			PostId:     req.PostId,
			GroupId:    req.GroupId,
			AuditState: uint32(group_post_api.POST_AUDIT_STATE_POST_AUDIT_APPLY),
			ApplyTime:  nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &group_post_api.ApplyRecommendResponse{
			Code: group_post_api.ApplyRecommendResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.ApplyRecommendResponse), nil
}

func (apiImpl *GroupPostApiImpl) CancelApplyRecommend(ctx context.Context, req *group_post_api.CancelApplyRecommendRequest) (*group_post_api.CancelApplyRecommendResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.CancelApplyRecommendResponse{
			Code:   group_post_api.CancelApplyRecommendResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, _, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.CancelApplyRecommendResponse{
			Code:   group_post_api.CancelApplyRecommendResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.CancelApplyRecommendResponse{
			Code:   group_post_api.CancelApplyRecommendResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if sessionItem.UserId != groupItem.OwnerUserId {
		return &group_post_api.CancelApplyRecommendResponse{
			Code:   group_post_api.CancelApplyRecommendResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := group_dao.PostDao.Exist(ctx, req.PostId, req.GroupId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_post_api.CancelApplyRecommendResponse{
			Code:   group_post_api.CancelApplyRecommendResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.RecommendAuditDao.Remove(sessCtx, req.GroupId, req.PostId)
		if err != nil {
			return nil, err
		}
		err = group_dao.RecommendDao.Remove(sessCtx, req.GroupId, req.PostId)
		if err != nil {
			return nil, err
		}
		return &group_post_api.CancelApplyRecommendResponse{
			Code: group_post_api.CancelApplyRecommendResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.CancelApplyRecommendResponse), nil
}
