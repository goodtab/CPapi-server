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

func (apiImpl *GroupPostApiImpl) AddComment(ctx context.Context, req *group_post_api.AddCommentRequest) (*group_post_api.AddCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.AddCommentResponse{
			Code:   group_post_api.AddCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.AddCommentResponse{
			Code:   group_post_api.AddCommentResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.AddCommentResponse{
			Code:   group_post_api.AddCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanAddComment) {
		return &group_post_api.AddCommentResponse{
			Code:   group_post_api.AddCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := group_dao.PostDao.Exist(ctx, req.PostId, req.GroupId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_post_api.AddCommentResponse{
			Code:   group_post_api.AddCommentResponse_CODE_NO_POST,
			ErrMsg: "帖子不存在",
		}, nil
	}

	commentId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.CommentDao.Insert(sessCtx, &group_dao.CommentInfoDbItem{
			CommentId:    commentId,
			PostId:       req.PostId,
			Content:      req.Content,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		count, err := group_dao.CommentDao.Count(sessCtx, req.PostId)
		if err != nil {
			return nil, err
		}
		err = group_dao.PostDao.UpdateCommentCount(sessCtx, req.PostId, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		return &group_post_api.AddCommentResponse{
			Code:      group_post_api.AddCommentResponse_CODE_OK,
			CommentId: commentId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.AddCommentResponse), nil
}

func (apiImpl *GroupPostApiImpl) ListComment(ctx context.Context, req *group_post_api.ListCommentRequest) (*group_post_api.ListCommentResponse, error) {
	emptyList := []*group_post_api.CommentInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.ListCommentResponse{
			Code:        group_post_api.ListCommentResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			CommentList: emptyList,
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.ListCommentResponse{
			Code:        group_post_api.ListCommentResponse_CODE_NO_GROUP,
			ErrMsg:      "兴趣组不存在",
			CommentList: emptyList,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.ListCommentResponse{
			Code:        group_post_api.ListCommentResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			CommentList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := group_dao.PostDao.Exist(ctx, req.PostId, req.GroupId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_post_api.ListCommentResponse{
			Code:        group_post_api.ListCommentResponse_CODE_NO_POST,
			ErrMsg:      "帖子不存在",
			CommentList: emptyList,
		}, nil
	}

	count, err := group_dao.CommentDao.Count(ctx, req.PostId)
	if err != nil {
		return nil, err
	}
	commentItemList, err := group_dao.CommentDao.List(ctx, req.PostId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	userIdList := []string{}
	for _, commentItem := range commentItemList {
		userIdList = append(userIdList, commentItem.CreateUserId)
		userIdList = append(userIdList, commentItem.UpdateUserId)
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
	commentList := []*group_post_api.CommentInfo{}
	for _, commentItem := range commentItemList {
		comment := commentItem.ToCommentInfo()
		createUser, ok := userItemMap[commentItem.CreateUserId]
		if ok {
			comment.CreateDisplayName = createUser.BasicInfo.DisplayName
			comment.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[commentItem.UpdateUserId]
		if ok {
			comment.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			comment.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		comment.UserPerm = &group_post_api.UserCommentPerm{
			CanRemoveComment: groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanRemoveComment || commentItem.CreateUserId == sessionItem.UserId,
			CanUpdateComment: groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanUpdateComment || commentItem.CreateUserId == sessionItem.UserId,
		}
		commentList = append(commentList, comment)
	}

	return &group_post_api.ListCommentResponse{
		Code:        group_post_api.ListCommentResponse_CODE_OK,
		TotalCount:  count,
		CommentList: commentList,
	}, nil
}

func (apiImpl *GroupPostApiImpl) GetComment(ctx context.Context, req *group_post_api.GetCommentRequest) (*group_post_api.GetCommentResponse, error) {
	emptyComment := &group_post_api.CommentInfo{
		UserPerm: &group_post_api.UserCommentPerm{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.GetCommentResponse{
			Code:    group_post_api.GetCommentResponse_CODE_WRONG_SESSION,
			ErrMsg:  "会话不存在",
			Comment: emptyComment,
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.GetCommentResponse{
			Code:    group_post_api.GetCommentResponse_CODE_NO_GROUP,
			ErrMsg:  "兴趣组不存在",
			Comment: emptyComment,
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.GetCommentResponse{
			Code:    group_post_api.GetCommentResponse_CODE_NO_PERMISSION,
			ErrMsg:  "没有权限",
			Comment: emptyComment,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := group_dao.PostDao.Exist(ctx, req.PostId, req.GroupId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &group_post_api.GetCommentResponse{
			Code:    group_post_api.GetCommentResponse_CODE_NO_POST,
			ErrMsg:  "帖子不存在",
			Comment: emptyComment,
		}, nil
	}

	commentItem, err := group_dao.CommentDao.Get(ctx, req.CommentId, req.PostId)
	if err != nil {
		return &group_post_api.GetCommentResponse{
			Code:    group_post_api.GetCommentResponse_CODE_NO_COMMENT,
			ErrMsg:  "评论不存在",
			Comment: emptyComment,
		}, nil
	}

	//补充成员信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{commentItem.CreateUserId, commentItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//生成结果
	comment := commentItem.ToCommentInfo()
	createUser, ok := userItemMap[commentItem.CreateUserId]
	if ok {
		comment.CreateDisplayName = createUser.BasicInfo.DisplayName
		comment.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[commentItem.UpdateUserId]
	if ok {
		comment.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		comment.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}
	comment.UserPerm = &group_post_api.UserCommentPerm{
		CanRemoveComment: groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanRemoveComment || commentItem.CreateUserId == sessionItem.UserId,
		CanUpdateComment: groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanUpdateComment || commentItem.CreateUserId == sessionItem.UserId,
	}

	return &group_post_api.GetCommentResponse{
		Code:    group_post_api.GetCommentResponse_CODE_OK,
		Comment: comment,
	}, nil
}

func (apiImpl *GroupPostApiImpl) UpdateComment(ctx context.Context, req *group_post_api.UpdateCommentRequest) (*group_post_api.UpdateCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.UpdateCommentResponse{
			Code:   group_post_api.UpdateCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.UpdateCommentResponse{
			Code:   group_post_api.UpdateCommentResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.UpdateCommentResponse{
			Code:   group_post_api.UpdateCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	commentItem, err := group_dao.CommentDao.Get(ctx, req.CommentId, req.PostId)
	if err != nil {
		return &group_post_api.UpdateCommentResponse{
			Code:   group_post_api.UpdateCommentResponse_CODE_NO_COMMENT,
			ErrMsg: "评论不存在",
		}, nil
	}
	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanUpdateComment || commentItem.CreateUserId == sessionItem.UserId) {
		return &group_post_api.UpdateCommentResponse{
			Code:   group_post_api.UpdateCommentResponse_CODE_NO_PERMISSION,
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
		err = group_dao.CommentDao.UpdateContent(sessCtx, req.CommentId, req.PostId, req.Content, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &group_post_api.UpdateCommentResponse{
			Code: group_post_api.UpdateCommentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.UpdateCommentResponse), nil
}

func (apiImpl *GroupPostApiImpl) RemoveComment(ctx context.Context, req *group_post_api.RemoveCommentRequest) (*group_post_api.RemoveCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &group_post_api.RemoveCommentResponse{
			Code:   group_post_api.RemoveCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	groupItem, memberItem, err := utils.GetGroupMember(ctx, req.GroupId, sessionItem.UserId)
	if err == utils.ErrNoGroup {
		return &group_post_api.RemoveCommentResponse{
			Code:   group_post_api.RemoveCommentResponse_CODE_NO_GROUP,
			ErrMsg: "兴趣组不存在",
		}, nil
	} else if err == utils.ErrNoGroupMember {
		return &group_post_api.RemoveCommentResponse{
			Code:   group_post_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	commentItem, err := group_dao.CommentDao.Get(ctx, req.CommentId, req.PostId)
	if err != nil {
		return &group_post_api.RemoveCommentResponse{
			Code: group_post_api.RemoveCommentResponse_CODE_OK,
		}, nil
	}
	if !(groupItem.OwnerUserId == sessionItem.UserId || memberItem.Perm.CanRemoveComment || commentItem.CreateUserId == sessionItem.UserId) {
		return &group_post_api.RemoveCommentResponse{
			Code:   group_post_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.CommentDao.Remove(sessCtx, req.CommentId, req.PostId)
		if err != nil {
			return nil, err
		}
		count, err := group_dao.CommentDao.Count(sessCtx, req.PostId)
		if err != nil {
			return nil, err
		}
		err = group_dao.PostDao.UpdateCommentCount(sessCtx, req.PostId, req.GroupId, count)
		if err != nil {
			return nil, err
		}
		return &group_post_api.RemoveCommentResponse{
			Code: group_post_api.RemoveCommentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.RemoveCommentResponse), nil
}
