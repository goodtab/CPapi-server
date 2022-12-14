package project_expert_qa_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_expert_qa_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectExpertQaApiImpl) UpsertExpert(ctx context.Context, req *project_expert_qa_api.UpsertExpertRequest) (*project_expert_qa_api.UpsertExpertResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.UpsertExpertResponse{
			Code:   project_expert_qa_api.UpsertExpertResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.UpsertExpertResponse{
			Code:   project_expert_qa_api.UpsertExpertResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.UpsertExpertResponse{
			Code:   project_expert_qa_api.UpsertExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.UpsertExpertResponse{
			Code:   project_expert_qa_api.UpsertExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_expert_qa_api.UpsertExpertResponse{
			Code:   project_expert_qa_api.UpsertExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查专家是否是项目成员
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.BasicInfo.ExpertUserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_expert_qa_api.UpsertExpertResponse{
			Code:   project_expert_qa_api.UpsertExpertResponse_CODE_EXPERT_NOT_MEMBER,
			ErrMsg: "不是项目成员",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = expert_qa_dao.ExpertInfoDao.Set(sessCtx, &expert_qa_dao.ExpertInfoDbItem{
			ProjectId: req.ProjectId,
			BasicInfo: expert_qa_dao.BasicExpertInfoDbItem{
				ExpertUserId:     req.BasicInfo.ExpertUserId,
				Title:            req.BasicInfo.Title,
				Intro:            req.BasicInfo.Intro,
				ExpertDomainList: req.BasicInfo.ExpertDomainList,
			},
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.UpsertExpertResponse{
			Code: project_expert_qa_api.UpsertExpertResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.UpsertExpertResponse), nil
}

func (apiImpl *ProjectExpertQaApiImpl) ListExpert(ctx context.Context, req *project_expert_qa_api.ListExpertRequest) (*project_expert_qa_api.ListExpertResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.ListExpertResponse{
			Code:   project_expert_qa_api.ListExpertResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.ListExpertResponse{
			Code:   project_expert_qa_api.ListExpertResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.ListExpertResponse{
			Code:   project_expert_qa_api.ListExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	expertItemList, err := expert_qa_dao.ExpertInfoDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	memberUserIdList := []string{}
	//补充成员信息
	for _, expertItem := range expertItemList {
		memberUserIdList = append(memberUserIdList, expertItem.BasicInfo.ExpertUserId)
		memberUserIdList = append(memberUserIdList, expertItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	expertInfoList := []*project_expert_qa_api.ExpertInfo{}
	for _, expertItem := range expertItemList {
		expertInfo := expertItem.ToExpertInfo()
		expertMemberInfo, ok := memberInfoMap[expertItem.BasicInfo.ExpertUserId]
		if ok {
			expertInfo.ExpertDisplayName = expertMemberInfo.DisplayName
			expertInfo.ExpertLogoUri = expertMemberInfo.LogoUri
		}
		createMemberInfo, ok := memberInfoMap[expertItem.CreateUserId]
		if ok {
			expertInfo.CreateDisplayName = createMemberInfo.DisplayName
			expertInfo.CreateLogoUri = createMemberInfo.LogoUri
		}
		expertInfoList = append(expertInfoList, expertInfo)
	}
	return &project_expert_qa_api.ListExpertResponse{
		Code:       project_expert_qa_api.ListExpertResponse_CODE_OK,
		ExpertList: expertInfoList,
	}, nil
}

func (apiImpl *ProjectExpertQaApiImpl) RemoveExpert(ctx context.Context, req *project_expert_qa_api.RemoveExpertRequest) (*project_expert_qa_api.RemoveExpertResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.RemoveExpertResponse{
			Code:   project_expert_qa_api.RemoveExpertResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.RemoveExpertResponse{
			Code:   project_expert_qa_api.RemoveExpertResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.RemoveExpertResponse{
			Code:   project_expert_qa_api.RemoveExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_expert_qa_api.RemoveExpertResponse{
			Code:   project_expert_qa_api.RemoveExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_expert_qa_api.RemoveExpertResponse{
			Code:   project_expert_qa_api.RemoveExpertResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := expert_qa_dao.ExpertInfoDao.Exist(ctx, req.ProjectId, req.ExpertUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_expert_qa_api.RemoveExpertResponse{
			Code:   project_expert_qa_api.RemoveExpertResponse_CODE_NO_EXPERT,
			ErrMsg: "目标专家不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = expert_qa_dao.ExpertInfoDao.Remove(sessCtx, req.ProjectId, req.ExpertUserId)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.RemoveExpertResponse{
			Code: project_expert_qa_api.RemoveExpertResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.RemoveExpertResponse), nil
}
