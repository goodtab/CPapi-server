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
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectExpertQaApiImpl) CreateQuestion(ctx context.Context, req *project_expert_qa_api.CreateQuestionRequest) (*project_expert_qa_api.CreateQuestionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.CreateQuestionResponse{
			Code:   project_expert_qa_api.CreateQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.CreateQuestionResponse{
			Code:   project_expert_qa_api.CreateQuestionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.CreateQuestionResponse{
			Code:   project_expert_qa_api.CreateQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.CreateQuestionResponse{
			Code:   project_expert_qa_api.CreateQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查专家是否还在项目中
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.BasicInfo.ExpertUserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_expert_qa_api.CreateQuestionResponse{
			Code:   project_expert_qa_api.CreateQuestionResponse_CODE_NO_EXPERT,
			ErrMsg: "目标专家已不是项目成员",
		}, nil
	}

	questionId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//写入问题
		err = expert_qa_dao.QuestionInfoDao.Insert(sessCtx, &expert_qa_dao.QuestionInfoDbItem{
			QuestionId:   questionId,
			ProjectId:    req.ProjectId,
			Title:        req.BasicInfo.Title,
			ExpertUserId: req.BasicInfo.ExpertUserId,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		//写入问题内容,msg
		err = dao.MsgDataDao.Insert(sessCtx, &dao.MsgDataDBItem{
			MsgId:          questionId,
			Content:        req.BasicInfo.Content,
			CreateUserId:   sessionItem.UserId,
			CreateUserType: int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_MEMBER),
			CreateTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		//增加未答问题计数
		err = expert_qa_dao.MemberStatusDao.IncNeedAnswerCount(sessCtx, req.ProjectId, req.BasicInfo.ExpertUserId)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.CreateQuestionResponse{
			Code:       project_expert_qa_api.CreateQuestionResponse_CODE_OK,
			QuestionId: questionId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.CreateQuestionResponse), nil
}

func (apiImpl *ProjectExpertQaApiImpl) UpdateQuestion(ctx context.Context, req *project_expert_qa_api.UpdateQuestionRequest) (*project_expert_qa_api.UpdateQuestionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查问题是否存在
	questionInfo, err := expert_qa_dao.QuestionInfoDao.Get(ctx, req.ProjectId, req.QuestionId)
	if err != nil {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}
	if questionInfo.Removed {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}
	//检查是否是提问者
	if questionInfo.CreateUserId != sessionItem.UserId {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查专家是否在项目中
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.BasicInfo.ExpertUserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code:   project_expert_qa_api.UpdateQuestionResponse_CODE_NO_EXPERT,
			ErrMsg: "目标专家已不是项目成员",
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		questionInfo.Title = req.BasicInfo.Title
		questionInfo.ExpertUserId = req.BasicInfo.ExpertUserId
		questionInfo.UpdateTime = nowTime
		err = expert_qa_dao.QuestionInfoDao.Update(sessCtx, questionInfo)
		if err != nil {
			return nil, err
		}
		err = dao.MsgDataDao.Update(sessCtx, req.QuestionId, req.BasicInfo.Content)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.UpdateQuestionResponse{
			Code: project_expert_qa_api.UpdateQuestionResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.UpdateQuestionResponse), nil
}

func (apiImpl *ProjectExpertQaApiImpl) ListQuestionKey(ctx context.Context, req *project_expert_qa_api.ListQuestionKeyRequest) (*project_expert_qa_api.ListQuestionKeyResponse, error) {
	emptyList := []*project_expert_qa_api.QuestionKeyInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.ListQuestionKeyResponse{
			Code:     project_expert_qa_api.ListQuestionKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.ListQuestionKeyResponse{
			Code:     project_expert_qa_api.ListQuestionKeyResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.ListQuestionKeyResponse{
			Code:     project_expert_qa_api.ListQuestionKeyResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	listParam := &expert_qa_dao.ListQuestionParam{
		ProjectId:            req.ProjectId,
		FilterByExpertUserId: req.FilterByExpertUserId,
		ExpertUserId:         req.ExpertUserId,
		FilterByRemoved:      true,
		Removed:              false,
	}
	count, err := expert_qa_dao.QuestionInfoDao.Count(ctx, listParam)
	if err != nil {
		return nil, err
	}
	questionItemList, err := expert_qa_dao.QuestionInfoDao.List(ctx, listParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补全成员信息
	memberUserIdList := []string{}
	for _, questionItem := range questionItemList {
		memberUserIdList = append(memberUserIdList, questionItem.ExpertUserId)
		memberUserIdList = append(memberUserIdList, questionItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	infoList := []*project_expert_qa_api.QuestionKeyInfo{}
	for _, questionItem := range questionItemList {
		info := questionItem.ToQuestionKeyInfo()
		expertMemberInfo, ok := memberInfoMap[questionItem.ExpertUserId]
		if ok {
			info.ExpertDisplayName = expertMemberInfo.DisplayName
			info.ExpertLogoUri = expertMemberInfo.LogoUri
		}
		createMemberInfo, ok := memberInfoMap[questionItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createMemberInfo.DisplayName
			info.CreateLogoUri = createMemberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_expert_qa_api.ListQuestionKeyResponse{
		Code:       project_expert_qa_api.ListQuestionKeyResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ProjectExpertQaApiImpl) GetQuestion(ctx context.Context, req *project_expert_qa_api.GetQuestionRequest) (*project_expert_qa_api.GetQuestionResponse, error) {
	emptyQuestion := &project_expert_qa_api.QuestionInfo{
		BasicInfo: &project_expert_qa_api.BasicQuestionInfo{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.GetQuestionResponse{
			Code:         project_expert_qa_api.GetQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			QuestionInfo: emptyQuestion,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.GetQuestionResponse{
			Code:         project_expert_qa_api.GetQuestionResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			QuestionInfo: emptyQuestion,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.GetQuestionResponse{
			Code:         project_expert_qa_api.GetQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			QuestionInfo: emptyQuestion,
		}, nil
	} else if err != nil {
		return nil, err
	}
	questionItem, err := expert_qa_dao.QuestionInfoDao.Get(ctx, req.ProjectId, req.QuestionId)
	if err != nil {
		return &project_expert_qa_api.GetQuestionResponse{
			Code:         project_expert_qa_api.GetQuestionResponse_CODE_NO_QUESTION,
			ErrMsg:       "问题不存在",
			QuestionInfo: emptyQuestion,
		}, nil
	}
	if questionItem.Removed {
		return &project_expert_qa_api.GetQuestionResponse{
			Code:         project_expert_qa_api.GetQuestionResponse_CODE_NO_QUESTION,
			ErrMsg:       "问题不存在",
			QuestionInfo: emptyQuestion,
		}, nil
	}
	contentItem, err := dao.MsgDataDao.Get(ctx, req.QuestionId)
	if err != nil {
		return &project_expert_qa_api.GetQuestionResponse{
			Code:         project_expert_qa_api.GetQuestionResponse_CODE_NO_QUESTION,
			ErrMsg:       "问题不存在",
			QuestionInfo: emptyQuestion,
		}, nil
	}
	//补全成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{questionItem.ExpertUserId, questionItem.CreateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	questionInfo := questionItem.ToQuestionInfo(contentItem.Content)
	expertMemberInfo, ok := memberInfoMap[questionItem.ExpertUserId]
	if ok {
		questionInfo.ExpertDisplayName = expertMemberInfo.DisplayName
		questionInfo.ExpertLogoUri = expertMemberInfo.LogoUri
	}
	createMemberInfo, ok := memberInfoMap[questionItem.CreateUserId]
	if ok {
		questionInfo.CreateDisplayName = createMemberInfo.DisplayName
		questionInfo.CreateLogoUri = createMemberInfo.LogoUri
	}
	return &project_expert_qa_api.GetQuestionResponse{
		Code:         project_expert_qa_api.GetQuestionResponse_CODE_OK,
		QuestionInfo: questionInfo,
	}, nil
}

func (apiImpl *ProjectExpertQaApiImpl) RemoveQuestion(ctx context.Context, req *project_expert_qa_api.RemoveQuestionRequest) (*project_expert_qa_api.RemoveQuestionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	questionItem, err := expert_qa_dao.QuestionInfoDao.Get(ctx, req.ProjectId, req.QuestionId)
	if err != nil {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}
	if questionItem.Removed {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_NO_QUESTION,
			ErrMsg: "问题不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || questionItem.CreateUserId == sessionItem.UserId) {
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code:   project_expert_qa_api.RemoveQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = expert_qa_dao.QuestionInfoDao.UpdateRemoveFlag(sessCtx, req.ProjectId, req.QuestionId, true)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.RemoveQuestionResponse{
			Code: project_expert_qa_api.RemoveQuestionResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.RemoveQuestionResponse), nil
}
