package project_appraise_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

//列出项目中用户得分
func (apiImpl *ProjectAppraiseApiImpl) ListScore(ctx context.Context, req *project_appraise_api.ListScoreRequest) (*project_appraise_api.ListScoreResponse, error) {
	if !req.UseAppraiseId {
		req.AppraiseId = ""
	}
	emptyScoreList := []*project_appraise_api.UserScoreInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.ListScoreResponse{
			Code:          project_appraise_api.ListScoreResponse_CODE_WRONG_SESSION,
			ErrMsg:        "会话不存在",
			ScoreInfoList: emptyScoreList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.ListScoreResponse{
			Code:          project_appraise_api.ListScoreResponse_CODE_NO_PROJECT,
			ErrMsg:        "项目不存在",
			ScoreInfoList: emptyScoreList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.ListScoreResponse{
			Code:          project_appraise_api.ListScoreResponse_CODE_NO_PERMISSION,
			ErrMsg:        "没有权限",
			ScoreInfoList: emptyScoreList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	if req.UseAppraiseId && req.AppraiseId != "" {
		appraiseItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.ProjectId, req.AppraiseId, true, false)
		if err != nil {
			return &project_appraise_api.ListScoreResponse{
				Code:          project_appraise_api.ListScoreResponse_CODE_NO_APPRAISE,
				ErrMsg:        "评估不存在",
				ScoreInfoList: emptyScoreList,
			}, nil
		}
		match := false
		for _, memberUserId := range appraiseItem.MemberUserIdList {
			if memberUserId == sessionItem.UserId {
				match = true
			}
		}
		if sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin || sessionItem.UserId == appraiseItem.CreateUserId {
			match = true
		}
		if !match {
			return &project_appraise_api.ListScoreResponse{
				Code:          project_appraise_api.ListScoreResponse_CODE_NO_PERMISSION,
				ErrMsg:        "没有权限",
				ScoreInfoList: emptyScoreList,
			}, nil
		}
	} else {
		//只有管理员可以查看
		if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
			return &project_appraise_api.ListScoreResponse{
				Code:          project_appraise_api.ListScoreResponse_CODE_NO_PERMISSION,
				ErrMsg:        "没有权限",
				ScoreInfoList: emptyScoreList,
			}, nil
		}
	}
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberUserIdList := []string{}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberUserIdList = append(memberUserIdList, memberInfo.MemberUserId)
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	scoreItemList, err := appraise_dao.AppraiseScoreDao.ListByUserId(ctx, req.ProjectId, req.AppraiseId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	scoreInfoList := []*project_appraise_api.UserScoreInfo{}
	for _, scoreItem := range scoreItemList {
		memberInfo, ok := memberInfoMap[scoreItem.UserId]
		if !ok {
			continue
		}
		hasMinMax := false
		if scoreItem.MinScore < scoreItem.MaxScore {
			hasMinMax = true
		}
		scoreInfoList = append(scoreInfoList, &project_appraise_api.UserScoreInfo{
			UserId:      scoreItem.UserId,
			DisplayName: memberInfo.DisplayName,
			LogoUri:     memberInfo.LogoUri,
			TotalScore:  scoreItem.TotalScore,
			VoteCount:   scoreItem.VoteCount,
			HasMinScore: hasMinMax,
			MinScore:    scoreItem.MinScore,
			HasMaxScore: hasMinMax,
			MaxScore:    scoreItem.MaxScore,
		})
	}
	return &project_appraise_api.ListScoreResponse{
		Code:          project_appraise_api.ListScoreResponse_CODE_OK,
		ScoreInfoList: scoreInfoList,
	}, nil
}
