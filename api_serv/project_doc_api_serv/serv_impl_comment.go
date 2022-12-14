package project_doc_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

//增加评论
func (apiImpl *ProjectDocApiImpl) AddComment(ctx context.Context, req *project_doc_api.AddCommentRequest) (*project_doc_api.AddCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查文档权限
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	canAdd := false
	if docItem.BaseInfo.DocPerm.ReadForAll {
		canAdd = true
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if userId == sessionItem.UserId {
				canAdd = true
				break
			}
		}
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canAdd = true
	}
	if !canAdd {
		return &project_doc_api.AddCommentResponse{
			Code:   project_doc_api.AddCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查引用评论
	if req.Comment.RefCommentId != "" {
		exist, err := project_doc_dao.DocCommentDao.Exist(ctx, req.ProjectId, req.DocId, req.Comment.RefCommentId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_doc_api.AddCommentResponse{
				Code:   project_doc_api.AddCommentResponse_CODE_NO_REF_COMMENT,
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
			MsgId:          commentId,
			Content:        req.Comment.CommentData,
			CreateUserId:   sessionItem.UserId,
			CreateUserType: int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_MEMBER),
			CreateTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = project_doc_dao.DocCommentDao.Insert(sessCtx, &project_doc_dao.DocCommentDbItem{
			CommentId: commentId,
			ProjectId: req.ProjectId,
			DocId:     req.DocId,
			BasicComment: project_doc_dao.BasicCommentDbItem{
				RefCommentId: req.Comment.RefCommentId,
			},
			SenderUserId: sessionItem.UserId,
			SendTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		//增加文档评论数
		err = project_doc_dao.DocDao.IncMsgCount(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId)
		if err != nil {
			return nil, err
		}

		return &project_doc_api.AddCommentResponse{
			Code:      project_doc_api.AddCommentResponse_CODE_OK,
			CommentId: commentId,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*project_doc_api.AddCommentResponse), nil
}

//列出评论
func (apiImpl *ProjectDocApiImpl) ListComment(ctx context.Context, req *project_doc_api.ListCommentRequest) (*project_doc_api.ListCommentResponse, error) {
	emptyList := []*project_doc_api.Comment{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.ListCommentResponse{
			Code:        project_doc_api.ListCommentResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			CommentList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.ListCommentResponse{
			Code:        project_doc_api.ListCommentResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			CommentList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.ListCommentResponse{
			Code:        project_doc_api.ListCommentResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			CommentList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查文档权限
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.ListCommentResponse{
			Code:        project_doc_api.ListCommentResponse_CODE_NO_DOC_SPACE,
			ErrMsg:      "文档空间不存在",
			CommentList: emptyList,
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.ListCommentResponse{
			Code:        project_doc_api.ListCommentResponse_CODE_NO_DOC,
			ErrMsg:      "文档不存在",
			CommentList: emptyList,
		}, nil
	}
	canList := false
	if docItem.BaseInfo.DocPerm.ReadForAll {
		canList = true
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if userId == sessionItem.UserId {
				canList = true
				break
			}
		}
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canList = true
	}
	if !canList {
		return &project_doc_api.ListCommentResponse{
			Code:        project_doc_api.ListCommentResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			CommentList: emptyList,
		}, nil
	}
	count, err := project_doc_dao.DocCommentDao.Count(ctx, req.ProjectId, req.DocId)
	if err != nil {
		return nil, err
	}
	commentItemList, err := project_doc_dao.DocCommentDao.List(ctx, req.ProjectId, req.DocId, int64(req.Offset), int64(req.Limit))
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
	commentList := []*project_doc_api.Comment{}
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
		commentInfo := commentItem.ToComment(content, logoUri, displayName, req.DocSpaceId)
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
	return &project_doc_api.ListCommentResponse{
		Code:        project_doc_api.ListCommentResponse_CODE_OK,
		TotalCount:  count,
		CommentList: commentList,
	}, nil
}

//删除评论
func (apiImpl *ProjectDocApiImpl) RemoveComment(ctx context.Context, req *project_doc_api.RemoveCommentRequest) (*project_doc_api.RemoveCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查文档权限
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	exist, err = project_doc_dao.DocDao.Exist(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	//检查评论
	commentItem, err := project_doc_dao.DocCommentDao.Get(ctx, req.ProjectId, req.DocId, req.CommentId)
	if err != nil {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_COMMENT,
			ErrMsg: "评论不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || commentItem.SenderUserId == sessionItem.UserId) {
		return &project_doc_api.RemoveCommentResponse{
			Code:   project_doc_api.RemoveCommentResponse_CODE_NO_PERMISSION,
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
		removeCount, err := project_doc_dao.DocCommentDao.Remove(sessCtx, req.ProjectId, req.DocId, req.CommentId)
		if err != nil {
			return nil, err
		}
		if removeCount > 0 {
			err = project_doc_dao.DocDao.DecMsgCount(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId)
			if err != nil {
				return nil, err
			}
		}
		return &project_doc_api.RemoveCommentResponse{
			Code: project_doc_api.RemoveCommentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_doc_api.RemoveCommentResponse), nil
}
