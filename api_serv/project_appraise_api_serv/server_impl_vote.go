package project_appraise_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_appraise"
	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

//保持草稿
func (apiImpl *ProjectAppraiseApiImpl) SetVoteDraft(ctx context.Context, req *project_appraise_api.SetVoteDraftRequest) (*project_appraise_api.SetVoteDraftResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查投票状态
	voteStateItem, err := appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
	if err != nil {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if voteStateItem.HasVote {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_HAS_VOTE,
			ErrMsg: "已经投过票",
		}, nil
	}
	//检查被投人员范围
	infoItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_NO_APPRAISE,
			ErrMsg: "没有评估",
		}, nil
	}
	targetUserMap := map[string]bool{}
	for _, targetUserId := range infoItem.MemberUserIdList {
		targetUserMap[targetUserId] = true
	}
	if len(req.VoteItemList) != len(targetUserMap) {
		return &project_appraise_api.SetVoteDraftResponse{
			Code:   project_appraise_api.SetVoteDraftResponse_CODE_WRONG_MEMBER,
			ErrMsg: "未匹配目标用户",
		}, nil
	}
	for _, item := range req.VoteItemList {
		if item.Score > 5 {
			return &project_appraise_api.SetVoteDraftResponse{
				Code:   project_appraise_api.SetVoteDraftResponse_CODE_WRONG_SCORE,
				ErrMsg: "分数异常",
			}, nil
		}
		ok := targetUserMap[item.TargetUserId]
		if !ok {
			return &project_appraise_api.SetVoteDraftResponse{
				Code:   project_appraise_api.SetVoteDraftResponse_CODE_WRONG_MEMBER,
				ErrMsg: "目标用户不在评估范围",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		dbItemList := []appraise_dao.VoteItemDbItem{}
		for _, item := range req.VoteItemList {
			dbItemList = append(dbItemList, appraise_dao.VoteItemDbItem{
				TargetUserId: item.TargetUserId,
				Score:        item.Score,
			})
		}
		err = appraise_dao.AppraiseVoteDao.Set(sessCtx, &appraise_dao.VoteInfoDbItem{
			AppraiseId: req.AppraiseId,
			UserId:     sessionItem.UserId,
			Draft:      true,
			ItemList:   dbItemList,
		})
		if err != nil {
			return nil, err
		}
		return &project_appraise_api.SetVoteDraftResponse{
			Code: project_appraise_api.SetVoteDraftResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_appraise_api.SetVoteDraftResponse), nil
}

//获得草稿
func (apiImpl *ProjectAppraiseApiImpl) GetVoteDraft(ctx context.Context, req *project_appraise_api.GetVoteDraftRequest) (*project_appraise_api.GetVoteDraftResponse, error) {
	emptyVoteInfo := &project_appraise_api.VoteInfo{
		ItemList: []*project_appraise_api.VoteItem{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.GetVoteDraftResponse{
			Code:     project_appraise_api.GetVoteDraftResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.GetVoteDraftResponse{
			Code:     project_appraise_api.GetVoteDraftResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			VoteInfo: emptyVoteInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.GetVoteDraftResponse{
			Code:     project_appraise_api.GetVoteDraftResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			VoteInfo: emptyVoteInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查评估是否存在
	appraiseItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return &project_appraise_api.GetVoteDraftResponse{
			Code:     project_appraise_api.GetVoteDraftResponse_CODE_NO_APPRAISE,
			ErrMsg:   "没有评估",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	//检查投票状态
	_, err = appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
	if err != nil {
		return &project_appraise_api.GetVoteDraftResponse{
			Code:     project_appraise_api.GetVoteDraftResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	exist, err := appraise_dao.AppraiseVoteDao.Exist(ctx, req.AppraiseId, sessionItem.UserId, true)
	if err != nil {
		return nil, err
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, appraiseItem.MemberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	voteItemList := []*project_appraise_api.VoteItem{}
	if !exist {
		for _, memberUserId := range appraiseItem.MemberUserIdList {
			voteItem := &project_appraise_api.VoteItem{
				TargetUserId: memberUserId,
				Score:        0,
			}
			memberInfo, ok := memberInfoMap[memberUserId]
			if ok {
				voteItem.TargetDisplayName = memberInfo.DisplayName
				voteItem.TargetLogoUri = memberInfo.LogoUri
			}
			voteItemList = append(voteItemList, voteItem)
		}
	} else {
		voteItem, err := appraise_dao.AppraiseVoteDao.Get(ctx, req.AppraiseId, sessionItem.UserId, true)
		if err != nil {
			return nil, err
		}
		for _, item := range voteItem.ItemList {
			voteItem := &project_appraise_api.VoteItem{
				TargetUserId: item.TargetUserId,
				Score:        item.Score,
			}
			memberInfo, ok := memberInfoMap[item.TargetUserId]
			if ok {
				voteItem.TargetDisplayName = memberInfo.DisplayName
				voteItem.TargetLogoUri = memberInfo.LogoUri
			}
			voteItemList = append(voteItemList, voteItem)
		}
	}
	voteInfo := &project_appraise_api.VoteInfo{
		UserId:     sessionItem.UserId,
		AppraiseId: req.AppraiseId,
		ItemList:   voteItemList,
	}
	return &project_appraise_api.GetVoteDraftResponse{
		Code:     project_appraise_api.GetVoteDraftResponse_CODE_OK,
		VoteInfo: voteInfo,
	}, nil
}

//投票
func (apiImpl *ProjectAppraiseApiImpl) Vote(ctx context.Context, req *project_appraise_api.VoteRequest) (*project_appraise_api.VoteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查投票状态
	voteStateItem, err := appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
	if err != nil {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if voteStateItem.HasVote {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_HAS_VOTE,
			ErrMsg: "已经投过票",
		}, nil
	}
	//检查被投人员范围
	infoItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_NO_APPRAISE,
			ErrMsg: "没有评估",
		}, nil
	}
	targetUserMap := map[string]bool{}
	for _, targetUserId := range infoItem.MemberUserIdList {
		targetUserMap[targetUserId] = true
	}
	if len(req.VoteItemList) != len(targetUserMap) {
		return &project_appraise_api.VoteResponse{
			Code:   project_appraise_api.VoteResponse_CODE_WRONG_MEMBER,
			ErrMsg: "未匹配目标用户",
		}, nil
	}
	for _, item := range req.VoteItemList {
		if item.Score > 5 || item.Score == 0 {
			return &project_appraise_api.VoteResponse{
				Code:   project_appraise_api.VoteResponse_CODE_WRONG_SCORE,
				ErrMsg: "分数异常",
			}, nil
		}
		ok := targetUserMap[item.TargetUserId]
		if !ok {
			return &project_appraise_api.VoteResponse{
				Code:   project_appraise_api.VoteResponse_CODE_WRONG_MEMBER,
				ErrMsg: "目标用户不在评估范围",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return apiImpl.realVote(sessCtx, req, sessionItem.UserId)
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_appraise.NewVoteNotice{
		ProjectId:  req.ProjectId,
		AppraiseId: req.AppraiseId,
	})
	return ret.(*project_appraise_api.VoteResponse), nil
}

func (apiImpl *ProjectAppraiseApiImpl) realVote(ctx mongo.SessionContext, req *project_appraise_api.VoteRequest, voteUserId string) (*project_appraise_api.VoteResponse, error) {
	//设置投票结果
	dbItemList := []appraise_dao.VoteItemDbItem{}
	for _, item := range req.VoteItemList {
		dbItemList = append(dbItemList, appraise_dao.VoteItemDbItem{
			TargetUserId: item.TargetUserId,
			Score:        item.Score,
		})
	}
	err := appraise_dao.AppraiseVoteDao.Set(ctx, &appraise_dao.VoteInfoDbItem{
		AppraiseId: req.AppraiseId,
		UserId:     voteUserId,
		Draft:      false,
		ItemList:   dbItemList,
	})
	if err != nil {
		return nil, err
	}
	//更新投票状态
	err = appraise_dao.AppraiseVoteStateDao.SetHasVote(ctx, req.ProjectId, req.AppraiseId, voteUserId, true)
	if err != nil {
		return nil, err
	}
	//更新评估信息的未投票人数
	err = appraise_dao.AppraiseInfoDao.DecUnVoteCount(ctx, req.ProjectId, req.AppraiseId)
	if err != nil {
		return nil, err
	}
	for _, item := range req.VoteItemList {
		//更新评估范围内目标用户得分
		err = appraise_dao.AppraiseScoreDao.IncScore(ctx, req.ProjectId, req.AppraiseId, item.TargetUserId, item.Score)
		if err != nil {
			return nil, err
		}
		err = appraise_dao.AppraiseScoreDao.UpdateMinScore(ctx, req.ProjectId, req.AppraiseId, item.TargetUserId, item.Score)
		if err != nil {
			return nil, err
		}
		err = appraise_dao.AppraiseScoreDao.UpdateMaxScore(ctx, req.ProjectId, req.AppraiseId, item.TargetUserId, item.Score)
		if err != nil {
			return nil, err
		}
		//更新项目范围内目标用户得分
		err = appraise_dao.AppraiseScoreDao.IncScore(ctx, req.ProjectId, "", item.TargetUserId, item.Score)
		if err != nil {
			return nil, err
		}
		//更新全局范围目标用户得分
		err = appraise_dao.UserScoreDao.IncScore(ctx, item.TargetUserId, item.Score)
		if err != nil {
			return nil, err
		}
	}
	return &project_appraise_api.VoteResponse{
		Code: project_appraise_api.VoteResponse_CODE_OK,
	}, nil
}

func (apiImpl *ProjectAppraiseApiImpl) RevokeVote(ctx context.Context, req *project_appraise_api.RevokeVoteRequest) (*project_appraise_api.RevokeVoteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.RevokeVoteResponse{
			Code:   project_appraise_api.RevokeVoteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.RevokeVoteResponse{
			Code:   project_appraise_api.RevokeVoteResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.RevokeVoteResponse{
			Code:   project_appraise_api.RevokeVoteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查投票状态
	voteStateItem, err := appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
	if err != nil {
		return &project_appraise_api.RevokeVoteResponse{
			Code:   project_appraise_api.RevokeVoteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !voteStateItem.HasVote {
		return &project_appraise_api.RevokeVoteResponse{
			Code:   project_appraise_api.RevokeVoteResponse_CODE_NOT_VOTE,
			ErrMsg: "还未投票",
		}, nil
	}
	//检查被投人员范围
	exist, err := appraise_dao.AppraiseInfoDao.Exist(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_appraise_api.RevokeVoteResponse{
			Code:   project_appraise_api.RevokeVoteResponse_CODE_NO_APPRAISE,
			ErrMsg: "没有评估",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//获取我的投票
		voteInfoItem, err := appraise_dao.AppraiseVoteDao.Get(sessCtx, req.AppraiseId, sessionItem.UserId, false)
		if err != nil {
			return nil, err
		}
		for _, voteItem := range voteInfoItem.ItemList {
			//去掉评估整体评分
			err = appraise_dao.AppraiseScoreDao.DecScore(sessCtx, req.ProjectId, req.AppraiseId, voteItem.TargetUserId, voteItem.Score)
			if err != nil {
				return nil, err
			}
			//去掉项目整体评分
			err = appraise_dao.AppraiseScoreDao.DecScore(sessCtx, req.ProjectId, "", voteItem.TargetUserId, voteItem.Score)
			if err != nil {
				return nil, err
			}
			//去掉用户评分
			err = appraise_dao.UserScoreDao.DecScore(sessCtx, voteItem.TargetUserId, voteItem.Score)
			if err != nil {
				return nil, err
			}
		}
		//删除我的投票
		err = appraise_dao.AppraiseVoteDao.Remove(sessCtx, req.AppraiseId, sessionItem.UserId, false)
		if err != nil {
			return nil, err
		}
		//写入草稿投票
		voteInfoItem.VoteId = ""
		voteInfoItem.Draft = true
		err = appraise_dao.AppraiseVoteDao.Set(sessCtx, voteInfoItem)
		if err != nil {
			return nil, err
		}
		//修改投票状态
		err = appraise_dao.AppraiseVoteStateDao.SetHasVote(sessCtx, req.ProjectId, req.AppraiseId, sessionItem.UserId, false)
		if err != nil {
			return nil, err
		}
		return &project_appraise_api.RevokeVoteResponse{
			Code: project_appraise_api.RevokeVoteResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_appraise.RevokeVoteNotice{
		ProjectId:  req.ProjectId,
		AppraiseId: req.AppraiseId,
	})
	return ret.(*project_appraise_api.RevokeVoteResponse), nil
}

//获取我的投票
func (apiImpl *ProjectAppraiseApiImpl) GetMyVote(ctx context.Context, req *project_appraise_api.GetMyVoteRequest) (*project_appraise_api.GetMyVoteResponse, error) {
	emptyVoteInfo := &project_appraise_api.VoteInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.GetMyVoteResponse{
			Code:     project_appraise_api.GetMyVoteResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.GetMyVoteResponse{
			Code:     project_appraise_api.GetMyVoteResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			VoteInfo: emptyVoteInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.GetMyVoteResponse{
			Code:     project_appraise_api.GetMyVoteResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			VoteInfo: emptyVoteInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查评估是否存在
	exist, err := appraise_dao.AppraiseInfoDao.Exist(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_appraise_api.GetMyVoteResponse{
			Code:     project_appraise_api.GetMyVoteResponse_CODE_NO_APPRAISE,
			ErrMsg:   "没有评估",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	//检查投票状态
	voteStateItem, err := appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
	if err != nil {
		return &project_appraise_api.GetMyVoteResponse{
			Code:     project_appraise_api.GetMyVoteResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	if !voteStateItem.HasVote {
		return &project_appraise_api.GetMyVoteResponse{
			Code:     project_appraise_api.GetMyVoteResponse_CODE_NO_VOTE,
			ErrMsg:   "未投票",
			VoteInfo: emptyVoteInfo,
		}, nil
	}
	voteItem, err := appraise_dao.AppraiseVoteDao.Get(ctx, req.AppraiseId, sessionItem.UserId, false)
	if err != nil {
		return nil, err
	}
	memberUserIdList := []string{}
	for _, item := range voteItem.ItemList {
		memberUserIdList = append(memberUserIdList, item.TargetUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	itemList := []*project_appraise_api.VoteItem{}
	for _, item := range voteItem.ItemList {
		voteItem := &project_appraise_api.VoteItem{
			TargetUserId: item.TargetUserId,
			Score:        item.Score,
		}
		memberInfo, ok := memberInfoMap[item.TargetUserId]
		if ok {
			voteItem.TargetDisplayName = memberInfo.DisplayName
			voteItem.TargetLogoUri = memberInfo.LogoUri
		}
		itemList = append(itemList, voteItem)
	}
	return &project_appraise_api.GetMyVoteResponse{
		Code: project_appraise_api.GetMyVoteResponse_CODE_OK,
		VoteInfo: &project_appraise_api.VoteInfo{
			UserId:     sessionItem.UserId,
			AppraiseId: req.AppraiseId,
			ItemList:   itemList,
		},
	}, nil
}
