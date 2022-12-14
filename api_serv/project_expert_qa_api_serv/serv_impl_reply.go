package project_expert_qa_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/proto-gen-go/project_expert_qa_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectExpertQaApiImpl) CreateReply(ctx context.Context, req *project_expert_qa_api.CreateReplyRequest) (*project_expert_qa_api.CreateReplyResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.CreateReplyResponse{
			Code:   project_expert_qa_api.CreateReplyResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.CreateReplyResponse{
			Code:   project_expert_qa_api.CreateReplyResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.CreateReplyResponse{
			Code:   project_expert_qa_api.CreateReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.CreateReplyResponse{
			Code:   project_expert_qa_api.CreateReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查问题是否存在
	questionItem, err := expert_qa_dao.QuestionInfoDao.Get(ctx, req.ProjectId, req.BasicInfo.QuestionId)
	if err != nil {
		return &project_expert_qa_api.CreateReplyResponse{
			Code:   project_expert_qa_api.CreateReplyResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}
	if questionItem.Removed {
		return &project_expert_qa_api.CreateReplyResponse{
			Code:   project_expert_qa_api.CreateReplyResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}

	replyId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = expert_qa_dao.ReplyInfoDao.Insert(sessCtx, &expert_qa_dao.ReplyInfoDbItem{
			ReplyId:      replyId,
			ProjectId:    req.ProjectId,
			QuestionId:   req.BasicInfo.QuestionId,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			Removed:      false,
		})
		if err != nil {
			return nil, err
		}
		err = dao.MsgDataDao.Insert(sessCtx, &dao.MsgDataDBItem{
			MsgId:          replyId,
			Content:        req.BasicInfo.Content,
			CreateUserId:   sessionItem.UserId,
			CreateUserType: int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_MEMBER),
			CreateTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.CreateReplyResponse{
			Code:    project_expert_qa_api.CreateReplyResponse_CODE_OK,
			ReplyId: replyId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.CreateReplyResponse), nil
}

func (apiImpl *ProjectExpertQaApiImpl) UpdateReply(ctx context.Context, req *project_expert_qa_api.UpdateReplyRequest) (*project_expert_qa_api.UpdateReplyResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查回复记录是否存在
	replyItem, err := expert_qa_dao.ReplyInfoDao.Get(ctx, req.ProjectId, req.ReplyId)
	if err != nil {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_REPLY,
			ErrMsg: "回复不存在",
		}, nil
	}
	if replyItem.Removed {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_REPLY,
			ErrMsg: "回复不存在",
		}, nil
	}
	//检查问题是否存在
	questionItem, err := expert_qa_dao.QuestionInfoDao.Get(ctx, req.ProjectId, req.BasicInfo.QuestionId)
	if err != nil {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}
	if questionItem.Removed {
		return &project_expert_qa_api.UpdateReplyResponse{
			Code:   project_expert_qa_api.UpdateReplyResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		replyItem.QuestionId = req.BasicInfo.QuestionId
		replyItem.UpdateTime = nowTime
		err = expert_qa_dao.ReplyInfoDao.Update(sessCtx, replyItem)
		if err != nil {
			return nil, err
		}
		err = dao.MsgDataDao.Update(sessCtx, req.ReplyId, req.BasicInfo.Content)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.UpdateReplyResponse{
			Code: project_expert_qa_api.UpdateReplyResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.UpdateReplyResponse), nil
}

func (apiImpl *ProjectExpertQaApiImpl) ListReply(ctx context.Context, req *project_expert_qa_api.ListReplyRequest) (*project_expert_qa_api.ListReplyResponse, error) {
	emptyList := []*project_expert_qa_api.ReplyInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.ListReplyResponse{
			Code:     project_expert_qa_api.ListReplyResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.ListReplyResponse{
			Code:     project_expert_qa_api.ListReplyResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.ListReplyResponse{
			Code:     project_expert_qa_api.ListReplyResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	count, err := expert_qa_dao.ReplyInfoDao.Count(ctx, req.ProjectId, req.QuestionId, true, false)
	if err != nil {
		return nil, err
	}
	replyItemList, err := expert_qa_dao.ReplyInfoDao.List(ctx, req.ProjectId, req.QuestionId, true, false, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	memberUserIdList := []string{}
	msgIdList := []string{}
	for _, replyItem := range replyItemList {
		memberUserIdList = append(memberUserIdList, replyItem.CreateUserId)
		msgIdList = append(msgIdList, replyItem.ReplyId)
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取内容
	msgItemMap, err := dao.MsgDataDao.ListById(ctx, msgIdList)
	if err != nil {
		return nil, err
	}
	//组装内容
	infoList := []*project_expert_qa_api.ReplyInfo{}
	for _, replyItem := range replyItemList {
		content := ""
		msgItem, ok := msgItemMap[replyItem.ReplyId]
		if ok {
			content = msgItem.Content
		}
		replyInfo := replyItem.ToReplyInfo(content)
		memberInfo, ok := memberInfoMap[replyItem.CreateUserId]
		if ok {
			replyInfo.CreateDisplayName = memberInfo.DisplayName
			replyInfo.CreateLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, replyInfo)
	}
	return &project_expert_qa_api.ListReplyResponse{
		Code:       project_expert_qa_api.ListReplyResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ProjectExpertQaApiImpl) RemoveReply(ctx context.Context, req *project_expert_qa_api.RemoveReplyRequest) (*project_expert_qa_api.RemoveReplyResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	replyItem, err := expert_qa_dao.ReplyInfoDao.Get(ctx, req.ProjectId, req.ReplyId)
	if err != nil {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_NO_REPLY,
			ErrMsg: "回复不存在",
		}, nil
	}
	if replyItem.Removed {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_NO_REPLY,
			ErrMsg: "回复不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || replyItem.CreateUserId == sessionItem.UserId) {
		return &project_expert_qa_api.RemoveReplyResponse{
			Code:   project_expert_qa_api.RemoveReplyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = expert_qa_dao.ReplyInfoDao.UpdateRemoveFlag(sessCtx, req.ProjectId, req.ReplyId, true)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.RemoveReplyResponse{
			Code: project_expert_qa_api.RemoveReplyResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.RemoveReplyResponse), nil
}
