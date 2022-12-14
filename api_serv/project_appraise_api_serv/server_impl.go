package project_appraise_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_appraise"
	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectAppraiseApiImpl struct {
	project_appraise_api.UnimplementedProjectAppraiseApiServer
}

//创建评估
func (apiImpl *ProjectAppraiseApiImpl) Create(ctx context.Context, req *project_appraise_api.CreateRequest) (*project_appraise_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.CreateResponse{
			Code:   project_appraise_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.BasicInfo.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.CreateResponse{
			Code:   project_appraise_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.CreateResponse{
			Code:   project_appraise_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_appraise_api.CreateResponse{
			Code:   project_appraise_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以创建
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_appraise_api.CreateResponse{
			Code:   project_appraise_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查成员是否在项目内
	memberCount, err := project_dao.MemberInfoDao.CountMemberById(ctx, req.BasicInfo.ProjectId, req.MemberUserIdList)
	if err != nil {
		return nil, err
	}
	if int(memberCount) != len(req.MemberUserIdList) || memberCount < 2 {
		return &project_appraise_api.CreateResponse{
			Code:   project_appraise_api.CreateResponse_CODE_WRONG_MEMBER,
			ErrMsg: "没有足够的成员",
		}, nil
	}

	appraiseId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//创建评估
		err = appraise_dao.AppraiseInfoDao.Insert(sessCtx, &appraise_dao.AppraiseInfoDbItem{
			AppraiseId: appraiseId,
			BasicInfo: appraise_dao.BasicAppraiseInfoDbItem{
				Title:     req.BasicInfo.Title,
				ProjectId: req.BasicInfo.ProjectId,
			},
			CreateUserId:      sessionItem.UserId,
			MemberUserIdList:  req.MemberUserIdList,
			CreateTime:        nowTime,
			UpdateTime:        nowTime,
			UnVoteMemberCount: uint32(len(req.MemberUserIdList)),
			RemoveFlag:        false,
		})
		if err != nil {
			return nil, err
		}

		for _, memberUserId := range req.MemberUserIdList {
			//创建成员投票状态
			err = appraise_dao.AppraiseVoteStateDao.Insert(sessCtx, &appraise_dao.AppraiseVoteStateDbItem{
				ProjectId:    req.BasicInfo.ProjectId,
				AppraiseId:   appraiseId,
				MemberUserId: memberUserId,
				HasVote:      false,
				CreateTime:   nowTime,
			})
			if err != nil {
				return nil, err
			}
			//创建成员得分记录
			err = appraise_dao.AppraiseScoreDao.Insert(sessCtx, &appraise_dao.AppraiseScoreDbItem{
				ProjectId:  req.BasicInfo.ProjectId,
				AppraiseId: appraiseId,
				UserId:     memberUserId,
				MinScore:   99,
				MaxScore:   0,
				TotalScore: 0,
				VoteCount:  0,
			})
			if err != nil {
				return nil, err
			}
		}

		return &project_appraise_api.CreateResponse{
			Code:       project_appraise_api.CreateResponse_CODE_OK,
			AppraiseId: appraiseId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addCreateEvent(sessionItem, req, projectItem, appraiseId, nowTime)
	api_common.SendNoticeToProjectScope(ctx, req.BasicInfo.ProjectId, &notices_appraise.NewAppraiseNotice{
		ProjectId:  req.BasicInfo.ProjectId,
		AppraiseId: appraiseId,
	})
	return ret.(*project_appraise_api.CreateResponse), nil
}

//更新评估
func (apiImpl *ProjectAppraiseApiImpl) Update(ctx context.Context, req *project_appraise_api.UpdateRequest) (*project_appraise_api.UpdateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.UpdateResponse{
			Code:   project_appraise_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.BasicInfo.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.UpdateResponse{
			Code:   project_appraise_api.UpdateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.UpdateResponse{
			Code:   project_appraise_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_appraise_api.UpdateResponse{
			Code:   project_appraise_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以修改
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_appraise_api.UpdateResponse{
			Code:   project_appraise_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查评估是否存在
	appraiseItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.BasicInfo.ProjectId, req.AppraiseId, true, false)
	if err != nil {

		return &project_appraise_api.UpdateResponse{
			Code:   project_appraise_api.UpdateResponse_CODE_NO_APPRAISE,
			ErrMsg: "评估不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := appraise_dao.AppraiseInfoDao.UpdateBasicInfo(sessCtx, req.BasicInfo.ProjectId, req.AppraiseId, &appraise_dao.BasicAppraiseInfoDbItem{
			Title:     req.BasicInfo.Title,
			ProjectId: req.BasicInfo.ProjectId,
		})
		if err != nil {
			return nil, err
		}
		return &project_appraise_api.UpdateResponse{
			Code: project_appraise_api.UpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addUpdateEvent(sessionItem, req, projectItem, appraiseItem, time.Now().UnixNano()/1e6)
	api_common.SendNoticeToProjectScope(ctx, req.BasicInfo.ProjectId, &notices_appraise.UpdateAppraiseNotice{
		ProjectId:  req.BasicInfo.ProjectId,
		AppraiseId: req.AppraiseId,
	})
	return ret.(*project_appraise_api.UpdateResponse), nil
}

//列出评估
func (apiImpl *ProjectAppraiseApiImpl) List(ctx context.Context, req *project_appraise_api.ListRequest) (*project_appraise_api.ListResponse, error) {
	emptyInfoList := []*project_appraise_api.AppraiseInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.ListResponse{
			Code:     project_appraise_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyInfoList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.ListResponse{
			Code:     project_appraise_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyInfoList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.ListResponse{
			Code:     project_appraise_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyInfoList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	count, err := appraise_dao.AppraiseInfoDao.Count(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	appraiseItemList, err := appraise_dao.AppraiseInfoDao.List(ctx, req.ProjectId, true, false, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	infoList := []*project_appraise_api.AppraiseInfo{}
	for _, appraiseItem := range appraiseItemList {
		infoList = append(infoList, appraiseItem.ToAppraiseInfo())
	}
	//补充用户信息
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, false, false)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	for _, info := range infoList {
		for _, memberInfo := range info.MemberList {
			item, ok := memberInfoMap[memberInfo.MemberUserId]
			if ok {
				memberInfo.MemberDisplayName = item.DisplayName
				memberInfo.MemberLogoUri = item.LogoUri
			}
		}
		item, ok := memberInfoMap[info.CreateUserId]
		if ok {
			info.CreateDisplayName = item.DisplayName
			info.CreateLogoUri = item.LogoUri
		}
	}
	//补充投票状态
	appraiseIdList := []string{}
	for _, appraiseItem := range appraiseItemList {
		appraiseIdList = append(appraiseIdList, appraiseItem.AppraiseId)
	}
	voteAppraiseIdList, err := appraise_dao.AppraiseVoteStateDao.ListHasVoteAppraiseId(ctx, req.ProjectId, sessionItem.UserId, appraiseIdList)
	if err != nil {
		return nil, err
	}
	voteAppraiseIdMap := map[string]bool{}
	for _, voteAppraiseId := range voteAppraiseIdList {
		voteAppraiseIdMap[voteAppraiseId] = true
	}
	for _, info := range infoList {
		hasMyVoteState := false
		for _, memberInfo := range info.MemberList {
			if memberInfo.MemberUserId == sessionItem.UserId {
				hasMyVoteState = true
				break
			}
		}
		info.HasMyVoteState = hasMyVoteState
		if !hasMyVoteState {
			continue
		}
		if voteAppraiseIdMap[info.AppraiseId] {
			info.MyVoteState = project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_DONE
		} else {
			info.MyVoteState = project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_UNDONE
		}
	}

	return &project_appraise_api.ListResponse{
		Code:       project_appraise_api.ListResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

//删除评估
func (apiImpl *ProjectAppraiseApiImpl) Remove(ctx context.Context, req *project_appraise_api.RemoveRequest) (*project_appraise_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.RemoveResponse{
			Code:   project_appraise_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.RemoveResponse{
			Code:   project_appraise_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.RemoveResponse{
			Code:   project_appraise_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_appraise_api.RemoveResponse{
			Code:   project_appraise_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_appraise_api.RemoveResponse{
			Code:   project_appraise_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	appraiseItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return &project_appraise_api.RemoveResponse{
			Code:   project_appraise_api.RemoveResponse_CODE_NO_APPRAISE,
			ErrMsg: "评估不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//更新删除标记
		err = appraise_dao.AppraiseInfoDao.SetRemoveFlag(sessCtx, req.ProjectId, req.AppraiseId)
		if err != nil {
			return nil, err
		}
		//删除用户投票状态
		for _, memberUserId := range appraiseItem.MemberUserIdList {
			err = appraise_dao.AppraiseVoteStateDao.Remove(sessCtx, req.ProjectId, req.AppraiseId, memberUserId)
			if err != nil {
				return nil, err
			}
		}
		//列出成员投票
		voteInfoItemList, err := appraise_dao.AppraiseVoteDao.ListByAppraise(sessCtx, req.AppraiseId, false)
		if err != nil {
			return nil, err
		}
		//保留评估投票记录和评估上的分数，只是不可被访问到

		for _, voteInfoItem := range voteInfoItemList {
			for _, voteItem := range voteInfoItem.ItemList {
				//去掉项目整体评分
				err = appraise_dao.AppraiseScoreDao.DecScore(sessCtx, req.ProjectId, "", voteItem.TargetUserId, voteItem.Score)
				if err != nil {
					return nil, err
				}
				//去掉用户整体评分
				err = appraise_dao.UserScoreDao.DecScore(sessCtx, voteItem.TargetUserId, voteItem.Score)
				if err != nil {
					return nil, err
				}
			}
		}
		return &project_appraise_api.RemoveResponse{
			Code: project_appraise_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addRemoveEvent(sessionItem, projectItem, appraiseItem, time.Now().UnixNano()/1e6)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_appraise.RemoveAppraiseNotice{
		ProjectId:  req.ProjectId,
		AppraiseId: req.AppraiseId,
	})
	return ret.(*project_appraise_api.RemoveResponse), nil
}

func (apiImpl *ProjectAppraiseApiImpl) Get(ctx context.Context, req *project_appraise_api.GetRequest) (*project_appraise_api.GetResponse, error) {
	emptyInfo := &project_appraise_api.AppraiseInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.GetResponse{
			Code:   project_appraise_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.GetResponse{
			Code:   project_appraise_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.GetResponse{
			Code:   project_appraise_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}
	infoItem, err := appraise_dao.AppraiseInfoDao.Get(ctx, req.ProjectId, req.AppraiseId, true, false)
	if err != nil {
		return &project_appraise_api.GetResponse{
			Code:   project_appraise_api.GetResponse_CODE_NO_APPRAISE,
			ErrMsg: "评估不存在",
			Info:   emptyInfo,
		}, nil
	}
	info := infoItem.ToAppraiseInfo()
	//补充用户信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, infoItem.MemberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	for _, memberItem := range info.MemberList {
		memberInfo, ok := memberInfoMap[memberItem.MemberUserId]
		if !ok {
			continue
		}
		memberItem.MemberDisplayName = memberInfo.DisplayName
		memberItem.MemberLogoUri = memberInfo.LogoUri
	}
	item, ok := memberInfoMap[info.CreateUserId]
	if ok {
		info.CreateDisplayName = item.DisplayName
		info.CreateLogoUri = item.LogoUri
	}
	//补充投票状态
	hasMyVoteState := false
	for _, memberItem := range info.MemberList {
		if memberItem.MemberUserId == sessionItem.UserId {
			hasMyVoteState = true
			break
		}
	}
	info.HasMyVoteState = hasMyVoteState
	if hasMyVoteState {
		voteStateItem, err := appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if voteStateItem.HasVote {
			info.MyVoteState = project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_DONE
		} else {
			info.MyVoteState = project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_UNDONE
		}

	}
	appraise_dao.AppraiseVoteStateDao.Get(ctx, req.ProjectId, req.AppraiseId, sessionItem.UserId)
	return &project_appraise_api.GetResponse{
		Code: project_appraise_api.GetResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *ProjectAppraiseApiImpl) ListByVoteState(ctx context.Context, req *project_appraise_api.ListByVoteStateRequest) (*project_appraise_api.ListByVoteStateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.ListByVoteStateResponse{
			Code:     project_appraise_api.ListByVoteStateResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: []*project_appraise_api.AppraiseInfo{},
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.ListByVoteStateResponse{
			Code:     project_appraise_api.ListByVoteStateResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: []*project_appraise_api.AppraiseInfo{},
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.ListByVoteStateResponse{
			Code:     project_appraise_api.ListByVoteStateResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: []*project_appraise_api.AppraiseInfo{},
		}, nil
	} else if err != nil {
		return nil, err
	}
	count, err := appraise_dao.AppraiseVoteStateDao.CountByState(ctx, req.ProjectId, sessionItem.UserId, req.MyVoteStateList)
	if err != nil {
		return nil, err
	}
	voteStateList, err := appraise_dao.AppraiseVoteStateDao.ListByState(ctx, req.ProjectId, sessionItem.UserId, req.MyVoteStateList, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	appraiseIdList := []string{}
	voteStateMap := map[string]bool{}
	for _, voteState := range voteStateList {
		appraiseIdList = append(appraiseIdList, voteState.AppraiseId)
		voteStateMap[voteState.AppraiseId] = voteState.HasVote
	}
	//列出评估
	appraiseItemList, err := appraise_dao.AppraiseInfoDao.ListById(ctx, req.ProjectId, appraiseIdList)
	if err != nil {
		return nil, err
	}
	infoList := []*project_appraise_api.AppraiseInfo{}
	for _, appraiseItem := range appraiseItemList {
		infoList = append(infoList, appraiseItem.ToAppraiseInfo())
	}
	//补充用户信息
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, false, false)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	for _, info := range infoList {
		for _, memberInfo := range info.MemberList {
			item, ok := memberInfoMap[memberInfo.MemberUserId]
			if ok {
				memberInfo.MemberDisplayName = item.DisplayName
				memberInfo.MemberLogoUri = item.LogoUri
			}
		}
		item, ok := memberInfoMap[info.CreateUserId]
		if ok {
			info.CreateDisplayName = item.DisplayName
			info.CreateLogoUri = item.LogoUri
		}
	}
	//设置投票状态
	for _, info := range infoList {
		info.HasMyVoteState = true
		if voteStateMap[info.AppraiseId] {
			info.MyVoteState = project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_DONE
		} else {
			info.MyVoteState = project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_UNDONE
		}
	}
	return &project_appraise_api.ListByVoteStateResponse{
		Code:       project_appraise_api.ListByVoteStateResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ProjectAppraiseApiImpl) GetMemberState(ctx context.Context, req *project_appraise_api.GetMemberStateRequest) (*project_appraise_api.GetMemberStateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_appraise_api.GetMemberStateResponse{
			Code:   project_appraise_api.GetMemberStateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_appraise_api.GetMemberStateResponse{
			Code:   project_appraise_api.GetMemberStateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_appraise_api.GetMemberStateResponse{
			Code:   project_appraise_api.GetMemberStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//获取状态
	doneCount, err := appraise_dao.AppraiseVoteStateDao.CountByState(ctx, req.ProjectId, sessionItem.UserId, []project_appraise_api.MY_VOTE_STATE{project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_DONE})
	if err != nil {
		return nil, err
	}
	unDoneCount, err := appraise_dao.AppraiseVoteStateDao.CountByState(ctx, req.ProjectId, sessionItem.UserId, []project_appraise_api.MY_VOTE_STATE{project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_UNDONE})
	if err != nil {
		return nil, err
	}
	return &project_appraise_api.GetMemberStateResponse{
		Code:        project_appraise_api.GetMemberStateResponse_CODE_OK,
		DoneCount:   doneCount,
		UnDoneCount: unDoneCount,
	}, nil
}
