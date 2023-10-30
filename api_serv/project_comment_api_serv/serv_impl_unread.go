package project_comment_api_serv

import (
	"context"
	"math"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_comment"
	"jihulab.com/linksaas/proto-gen-go/project_comment_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/api_coll_dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/dao/comment_dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectCommentApiImpl) GetUnReadState(ctx context.Context, req *project_comment_api.GetUnReadStateRequest) (*project_comment_api.GetUnReadStateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_comment_api.GetUnReadStateResponse{
			Code:   project_comment_api.GetUnReadStateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_comment_api.GetUnReadStateResponse{
			Code:   project_comment_api.GetUnReadStateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_comment_api.GetUnReadStateResponse{
			Code:   project_comment_api.GetUnReadStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := comment_dao.UnReadDao.Count(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	return &project_comment_api.GetUnReadStateResponse{
		Code:        project_comment_api.GetUnReadStateResponse_CODE_OK,
		UnReadCount: count,
	}, nil
}

func (apiImpl *ProjectCommentApiImpl) ListUnRead(ctx context.Context, req *project_comment_api.ListUnReadRequest) (*project_comment_api.ListUnReadResponse, error) {
	emptyList := []*project_comment_api.UnReadInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_comment_api.ListUnReadResponse{
			Code:           project_comment_api.ListUnReadResponse_CODE_WRONG_SESSION,
			ErrMsg:         "会话不存在",
			UnReadInfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_comment_api.ListUnReadResponse{
			Code:           project_comment_api.ListUnReadResponse_CODE_NO_PROJECT,
			ErrMsg:         "项目不存在",
			UnReadInfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_comment_api.ListUnReadResponse{
			Code:           project_comment_api.ListUnReadResponse_CODE_NO_PERMISSION,
			ErrMsg:         "没有权限",
			UnReadInfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := comment_dao.UnReadDao.Count(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	unReadItemList, err := comment_dao.UnReadDao.List(ctx, req.ProjectId, sessionItem.UserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	titleMap, err := apiImpl.calcTitleMap(ctx, req.ProjectId, unReadItemList)
	if err != nil {
		return nil, err
	}

	//生成结果
	infoList := []*project_comment_api.UnReadInfo{}
	for _, unReadItem := range unReadItemList {
		info := unReadItem.ToUnReadInfo()
		info.Title = titleMap[unReadItem.TargetId]
		infoList = append(infoList, info)
	}

	return &project_comment_api.ListUnReadResponse{
		Code:           project_comment_api.ListUnReadResponse_CODE_OK,
		TotalCount:     count,
		UnReadInfoList: infoList,
	}, nil
}

func (apiImpl *ProjectCommentApiImpl) calcTitleMap(ctx context.Context, projectId string, unReadItemList []*comment_dao.UnReadInfoDbItem) (map[string]string, error) {
	entryIdList := []string{}
	reqIdList := []string{}
	issueIdList := []string{}
	pipeLineIdList := []string{}
	apiCollIdList := []string{}
	dataAnnoIdList := []string{}

	for _, unReadItem := range unReadItemList {
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY) {
			entryIdList = append(entryIdList, unReadItem.TargetId)
		}
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_REQUIRE_MENT) {
			reqIdList = append(reqIdList, unReadItem.TargetId)
		}
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_TASK) {
			issueIdList = append(issueIdList, unReadItem.TargetId)
		}
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_BUG) {
			issueIdList = append(issueIdList, unReadItem.TargetId)
		}
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_CI_CD) {
			pipeLineIdList = append(pipeLineIdList, unReadItem.TargetId)
		}
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_API_COLL) {
			apiCollIdList = append(apiCollIdList, unReadItem.TargetId)
		}
		if unReadItem.TargetType == uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_DATA_ANNO) {
			dataAnnoIdList = append(dataAnnoIdList, unReadItem.TargetId)
		}
	}

	retMap := map[string]string{}
	if len(entryIdList) != 0 {
		itemList, err := project_entry_dao.EntryDao.ListById(ctx, entryIdList)
		if err != nil {
			return nil, err
		}
		for _, item := range itemList {
			retMap[item.EntryId] = item.EntryTitle
		}
	}
	if len(reqIdList) != 0 {
		itemList, err := requirement_dao.RequirementInfoDao.ListById(ctx, projectId, reqIdList)
		if err != nil {
			return nil, err
		}
		for _, item := range itemList {
			retMap[item.RequirementId] = item.BaseInfo.Title
		}
	}
	if len(issueIdList) != 0 {
		itemList, err := issue_dao.IssueDao.ListById(ctx, projectId, issueIdList)
		if err != nil {
			return nil, err
		}
		for _, item := range itemList {
			retMap[item.IssueId] = item.BasicInfo.Title
		}
	}
	if len(pipeLineIdList) != 0 {
		itemList, err := cicd_dao.PipeLineIndexDao.ListById(ctx, projectId, pipeLineIdList)
		if err != nil {
			return nil, err
		}
		for _, item := range itemList {
			retMap[item.PipeLineId] = item.PipeLineName
		}
	}
	if len(apiCollIdList) != 0 {
		itemList, err := api_coll_dao.InfoDao.ListById(ctx, projectId, apiCollIdList)
		if err != nil {
			return nil, err
		}
		for _, item := range itemList {
			retMap[item.ApiCollId] = item.Name
		}
	}
	if len(dataAnnoIdList) != 0 {
		itemList, err := data_anno_dao.AnnoProjectDao.ListById(ctx, projectId, dataAnnoIdList, 0, math.MaxInt64)
		if err != nil {
			return nil, err
		}
		for _, item := range itemList {
			retMap[item.AnnoProjectId] = item.BaseInfo.Name
		}
	}
	return retMap, nil
}

func (apiImpl *ProjectCommentApiImpl) CheckUnRead(ctx context.Context, req *project_comment_api.CheckUnReadRequest) (*project_comment_api.CheckUnReadResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_comment_api.CheckUnReadResponse{
			Code:   project_comment_api.CheckUnReadResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_comment_api.CheckUnReadResponse{
			Code:   project_comment_api.CheckUnReadResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_comment_api.CheckUnReadResponse{
			Code:   project_comment_api.CheckUnReadResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := comment_dao.UnReadDao.Exist(ctx, req.ProjectId, sessionItem.UserId, uint32(req.TargetType), req.TargetId)
	if err != nil {
		return nil, err
	}
	return &project_comment_api.CheckUnReadResponse{
		Code:      project_comment_api.CheckUnReadResponse_CODE_OK,
		HasUnRead: exist,
	}, nil
}

func (apiImpl *ProjectCommentApiImpl) RemoveUnRead(ctx context.Context, req *project_comment_api.RemoveUnReadRequest) (*project_comment_api.RemoveUnReadResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_comment_api.RemoveUnReadResponse{
			Code:   project_comment_api.RemoveUnReadResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_comment_api.RemoveUnReadResponse{
			Code:   project_comment_api.RemoveUnReadResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_comment_api.RemoveUnReadResponse{
			Code:   project_comment_api.RemoveUnReadResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := comment_dao.UnReadDao.Exist(ctx, req.ProjectId, sessionItem.UserId, uint32(req.TargetType), req.TargetId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_comment_api.RemoveUnReadResponse{
			Code: project_comment_api.RemoveUnReadResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = comment_dao.UnReadDao.Remove(sessCtx, req.ProjectId, sessionItem.UserId, uint32(req.TargetType), req.TargetId)
		if err != nil {
			return nil, err
		}
		return &project_comment_api.RemoveUnReadResponse{
			Code: project_comment_api.RemoveUnReadResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToUser(ctx, sessionItem.UserId, &notices_comment.RemoveUnReadNotice{
		ProjectId: req.ProjectId,
	})
	return ret.(*project_comment_api.RemoveUnReadResponse), nil
}
