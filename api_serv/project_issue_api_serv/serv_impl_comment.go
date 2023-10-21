package project_issue_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectIssueApiImpl) AddComment(ctx context.Context, req *project_issue_api.AddCommentRequest) (*project_issue_api.AddCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.AddCommentResponse{
			Code:   project_issue_api.AddCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.AddCommentResponse{
			Code:   project_issue_api.AddCommentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.AddCommentResponse{
			Code:   project_issue_api.AddCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查issue是否存在
	exist, err := issue_dao.IssueDao.Exist(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_issue_api.AddCommentResponse{
			Code:   project_issue_api.AddCommentResponse_CODE_NO_ISSUE,
			ErrMsg: "工单不存在",
		}, nil
	}
	//检查引用评论
	if req.Comment.RefCommentId != "" {
		exist, err := issue_dao.IssueCommentDao.Exist(ctx, req.ProjectId, req.IssueId, req.Comment.RefCommentId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_issue_api.AddCommentResponse{
				Code:   project_issue_api.AddCommentResponse_CODE_NO_REF_COMMENT,
				ErrMsg: "引用评论不存在",
			}, nil
		}
	}

	//添加评论
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	commentId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = dao.MsgDataDao.Insert(sessCtx, &dao.MsgDataDBItem{
			MsgId:        commentId,
			Content:      req.Comment.CommentData,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = issue_dao.IssueCommentDao.Insert(sessCtx, &issue_dao.IssueCommentDbItem{
			CommentId: commentId,
			ProjectId: req.ProjectId,
			IssueId:   req.IssueId,
			BasicComment: issue_dao.BasicCommentDbItem{
				RefCommentId: req.Comment.RefCommentId,
			},
			SenderUserId: sessionItem.UserId,
			SendTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = issue_dao.IssueDao.IncMsgCount(sessCtx, req.ProjectId, req.IssueId)
		if err != nil {
			return nil, err
		}

		return &project_issue_api.AddCommentResponse{
			Code:      project_issue_api.AddCommentResponse_CODE_OK,
			CommentId: commentId,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*project_issue_api.AddCommentResponse), nil
}

func (apiImpl *ProjectIssueApiImpl) ListComment(ctx context.Context, req *project_issue_api.ListCommentRequest) (*project_issue_api.ListCommentResponse, error) {
	emptyIssueList := []*project_issue_api.Comment{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.ListCommentResponse{
			Code:        project_issue_api.ListCommentResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			CommentList: emptyIssueList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.ListCommentResponse{
			Code:        project_issue_api.ListCommentResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			CommentList: emptyIssueList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.ListCommentResponse{
			Code:        project_issue_api.ListCommentResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			CommentList: emptyIssueList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := issue_dao.IssueDao.Exist(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_issue_api.ListCommentResponse{
			Code:        project_issue_api.ListCommentResponse_CODE_NO_ISSUE,
			ErrMsg:      "工单不存在",
			CommentList: emptyIssueList,
		}, nil
	}
	count, err := issue_dao.IssueCommentDao.Count(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return nil, err
	}
	commentItemList, err := issue_dao.IssueCommentDao.List(ctx, req.ProjectId, req.IssueId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	commentIdList := []string{}
	for _, commentItem := range commentItemList {
		commentIdList = append(commentIdList, commentItem.CommentId)
		if commentItem.BasicComment.RefCommentId != "" {
			commentIdList = append(commentIdList, commentItem.BasicComment.RefCommentId)
		}
	}
	contentMap, err := dao.MsgDataDao.ListById(ctx, commentIdList)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, contentItem := range contentMap {
		memberUserIdList = append(memberUserIdList, contentItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	commentList := []*project_issue_api.Comment{}
	for _, commentItem := range commentItemList {
		content := ""
		contentItem, ok := contentMap[commentItem.CommentId]
		if ok {
			content = contentItem.Content
		}
		logoUri := ""
		displayName := ""
		memberInfo, ok := memberInfoMap[commentItem.SenderUserId]
		if ok {
			logoUri = memberInfo.LogoUri
			displayName = memberInfo.DisplayName
		}
		commentInfo := commentItem.ToComment(content, logoUri, displayName)
		if commentItem.BasicComment.RefCommentId != "" {
			refContentItem, ok := contentMap[commentItem.BasicComment.RefCommentId]
			if ok {
				commentInfo.RefCommentData = refContentItem.Content
				memberInfo, ok = memberInfoMap[refContentItem.CreateUserId]
				if ok {
					commentInfo.RefUserLogoUri = memberInfo.LogoUri
					commentInfo.RefUserDisplayName = memberInfo.DisplayName
				}
			}
		}
		commentList = append(commentList, commentInfo)

	}
	return &project_issue_api.ListCommentResponse{
		Code:        project_issue_api.ListCommentResponse_CODE_OK,
		TotalCount:  count,
		CommentList: commentList,
	}, nil
}

func (apiImpl *ProjectIssueApiImpl) RemoveComment(ctx context.Context, req *project_issue_api.RemoveCommentRequest) (*project_issue_api.RemoveCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.RemoveCommentResponse{
			Code:   project_issue_api.RemoveCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.RemoveCommentResponse{
			Code:   project_issue_api.RemoveCommentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.RemoveCommentResponse{
			Code:   project_issue_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := issue_dao.IssueDao.Exist(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_issue_api.RemoveCommentResponse{
			Code:   project_issue_api.RemoveCommentResponse_CODE_NO_ISSUE,
			ErrMsg: "工单不存在",
		}, nil
	}
	commentItem, err := issue_dao.IssueCommentDao.Get(ctx, req.ProjectId, req.IssueId, req.CommentId)
	if err != nil {
		return &project_issue_api.RemoveCommentResponse{
			Code:   project_issue_api.RemoveCommentResponse_CODE_NO_COMMENT,
			ErrMsg: "评论不存在",
		}, nil
	}
	//只有管理员和当前用户可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || commentItem.SenderUserId == sessionItem.UserId) {
		return &project_issue_api.RemoveCommentResponse{
			Code:   project_issue_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = dao.MsgDataDao.Remove(sessCtx, req.CommentId)
		if err != nil {
			return nil, err
		}
		removeCount, err := issue_dao.IssueCommentDao.Remove(sessCtx, req.ProjectId, req.IssueId, req.CommentId)
		if err != nil {
			return nil, err
		}
		if removeCount > 0 {
			err = issue_dao.IssueDao.DecMsgCount(sessCtx, req.ProjectId, req.IssueId)
			if err != nil {
				return nil, err
			}
		}
		return &project_issue_api.RemoveCommentResponse{
			Code: project_issue_api.RemoveCommentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_issue_api.RemoveCommentResponse), nil
}
