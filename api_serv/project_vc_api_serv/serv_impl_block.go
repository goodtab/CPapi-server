package project_vc_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_vc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_vc_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectVcApiImpl) CreateBlock(ctx context.Context, req *project_vc_api.CreateBlockRequest) (*project_vc_api.CreateBlockResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.CreateBlockResponse{
			Code:   project_vc_api.CreateBlockResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.CreateBlockResponse{
			Code:   project_vc_api.CreateBlockResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.CreateBlockResponse{
			Code:   project_vc_api.CreateBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.CreateBlockResponse{
			Code:   project_vc_api.CreateBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//管理员才有权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_vc_api.CreateBlockResponse{
			Code:   project_vc_api.CreateBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := project_vc_dao.BlockCollDao.Exist(ctx, req.ProjectId, req.BlockCollId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.CreateBlockResponse{
			Code:   project_vc_api.CreateBlockResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}

	blockId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_vc_dao.BlockDao.Insert(sessCtx, &project_vc_dao.BlockDbItem{
			BlockId: blockId,
			BaseInfo: project_vc_dao.BaseBlockDbItem{
				Title: req.BaseInfo.Title,
			},
			BlockCollId:  req.BlockCollId,
			ProjectId:    req.ProjectId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			Removed:      false,
		})
		if err != nil {
			return nil, err
		}
		err = project_vc_dao.BlockCollDao.IncBlockCount(sessCtx, req.ProjectId, req.BlockCollId)
		if err != nil {
			return nil, err
		}
		return &project_vc_api.CreateBlockResponse{
			Code:    project_vc_api.CreateBlockResponse_CODE_OK,
			BlockId: blockId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.CreateBlockResponse), nil
}

func (apiImpl *ProjectVcApiImpl) UpdateBlock(ctx context.Context, req *project_vc_api.UpdateBlockRequest) (*project_vc_api.UpdateBlockResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//管理员才有权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := project_vc_dao.BlockCollDao.Exist(ctx, req.ProjectId, req.BlockCollId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}
	exist, err = project_vc_dao.BlockDao.Exist(ctx, req.ProjectId, req.BlockCollId, req.BlockId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.UpdateBlockResponse{
			Code:   project_vc_api.UpdateBlockResponse_CODE_NO_BLOCK,
			ErrMsg: "可变内容不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_vc_dao.BlockDao.UpdateBaseInfo(sessCtx, req.ProjectId, req.BlockCollId, req.BlockId, &project_vc_dao.BaseBlockDbItem{
			Title: req.BaseInfo.Title,
		})
		if err != nil {
			return nil, err
		}
		return &project_vc_api.UpdateBlockResponse{
			Code: project_vc_api.UpdateBlockResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.UpdateBlockResponse), nil
}

func (apiImpl *ProjectVcApiImpl) ListBlock(ctx context.Context, req *project_vc_api.ListBlockRequest) (*project_vc_api.ListBlockResponse, error) {
	emptyList := []*project_vc_api.Block{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.ListBlockResponse{
			Code:      project_vc_api.ListBlockResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			BlockList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.ListBlockResponse{
			Code:      project_vc_api.ListBlockResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			BlockList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.ListBlockResponse{
			Code:      project_vc_api.ListBlockResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			BlockList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	blockCollItem, err := project_vc_dao.BlockCollDao.Get(ctx, req.ProjectId, req.BlockCollId)
	if err != nil {
		return &project_vc_api.ListBlockResponse{
			Code:      project_vc_api.ListBlockResponse_CODE_NO_BLOCK_COLL,
			ErrMsg:    "可变内容集合不存在",
			BlockList: emptyList,
		}, nil
	}
	if blockCollItem.Removed {
		return &project_vc_api.ListBlockResponse{
			Code:      project_vc_api.ListBlockResponse_CODE_NO_BLOCK_COLL,
			ErrMsg:    "可变内容集合不存在",
			BlockList: emptyList,
		}, nil
	}

	count, err := project_vc_dao.BlockDao.Count(ctx, req.ProjectId, req.BlockCollId, true, false)
	if err != nil {
		return nil, err
	}
	blockItemList, err := project_vc_dao.BlockDao.List(ctx, req.ProjectId, req.BlockCollId, true, false, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补全成员信息
	memberUserIdList := []string{}
	for _, blockItem := range blockItemList {
		memberUserIdList = append(memberUserIdList, blockItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	blockInfoList := []*project_vc_api.Block{}
	for _, blockItem := range blockItemList {
		blockInfo := blockItem.ToBlock()
		blockInfo.UpdateUrl = fmt.Sprintf("%s/vc/%s", apiImpl.webAddr, blockInfo.BlockId)
		if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
			blockInfo.AccessToken = blockCollItem.AccessToken
		}
		memberInfo, ok := memberInfoMap[blockItem.CreateUserId]
		if ok {
			blockInfo.CreateDisplayName = memberInfo.DisplayName
		}
		blockInfoList = append(blockInfoList, blockInfo)
	}
	return &project_vc_api.ListBlockResponse{
		Code:       project_vc_api.ListBlockResponse_CODE_OK,
		TotalCount: count,
		BlockList:  blockInfoList,
	}, nil
}

func (apiImpl *ProjectVcApiImpl) RemoveBlock(ctx context.Context, req *project_vc_api.RemoveBlockRequest) (*project_vc_api.RemoveBlockResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//管理员才有权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := project_vc_dao.BlockCollDao.Exist(ctx, req.ProjectId, req.BlockCollId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}
	exist, err = project_vc_dao.BlockDao.Exist(ctx, req.ProjectId, req.BlockCollId, req.BlockId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.RemoveBlockResponse{
			Code:   project_vc_api.RemoveBlockResponse_CODE_NO_BLOCK,
			ErrMsg: "可变内容不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateCount, err := project_vc_dao.BlockDao.UpdateRemoveFlag(sessCtx, req.ProjectId, req.BlockCollId, req.BlockId, true)
		if err != nil {
			return nil, err
		}
		if updateCount > 0 {
			err = project_vc_dao.BlockCollDao.DecBlockCount(sessCtx, req.ProjectId, req.BlockCollId)
			if err != nil {
				return nil, err
			}
		}
		return &project_vc_api.RemoveBlockResponse{
			Code: project_vc_api.RemoveBlockResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.RemoveBlockResponse), nil
}

func (apiImpl *ProjectVcApiImpl) UpdateBlockContent(ctx context.Context, req *project_vc_api.UpdateBlockContentRequest) (*project_vc_api.UpdateBlockContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//管理员才有权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := project_vc_dao.BlockCollDao.Exist(ctx, req.ProjectId, req.BlockCollId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}
	exist, err = project_vc_dao.BlockDao.Exist(ctx, req.ProjectId, req.BlockCollId, req.BlockId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_vc_api.UpdateBlockContentResponse{
			Code:   project_vc_api.UpdateBlockContentResponse_CODE_NO_BLOCK,
			ErrMsg: "可变内容不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_vc_dao.BlockContentDao.Insert(sessCtx, &project_vc_dao.BlockContentDbItem{
			BlockId:     req.BlockId,
			TimeStamp:   time.Now().UnixNano() / 1e6,
			ContentType: uint32(req.ContentType),
			Content:     req.Content,
		})
		if err != nil {
			return nil, err
		}
		//清除多余的历史记录
		timeStampList, err := project_vc_dao.BlockContentDao.DistinctTimeStamp(sessCtx, req.BlockId)
		if err != nil {
			return nil, err
		}
		if len(timeStampList) > 10 {
			err = project_vc_dao.BlockContentDao.RemoveTimeStamp(sessCtx, req.BlockId, timeStampList[10:])
			if err != nil {
				return nil, err
			}
		}
		return &project_vc_api.UpdateBlockContentResponse{
			Code: project_vc_api.UpdateBlockContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.UpdateBlockContentResponse), nil
}

func (apiImpl *ProjectVcApiImpl) GetBlockContent(ctx context.Context, req *project_vc_api.GetBlockContentRequest) (*project_vc_api.GetBlockContentResponse, error) {
	emptyBaseInfo := &project_vc_api.BaseBlock{}
	emptyList := []*project_vc_api.BlockContent{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.GetBlockContentResponse{
			Code:     project_vc_api.GetBlockContentResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			BaseInfo: emptyBaseInfo,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.GetBlockContentResponse{
			Code:        project_vc_api.GetBlockContentResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			BaseInfo:    emptyBaseInfo,
			ContentList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.GetBlockContentResponse{
			Code:        project_vc_api.GetBlockContentResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			BaseInfo:    emptyBaseInfo,
			ContentList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	blockCollItem, err := project_vc_dao.BlockCollDao.Get(ctx, req.ProjectId, req.BlockCollId)
	if err != nil {
		return &project_vc_api.GetBlockContentResponse{
			Code:        project_vc_api.GetBlockContentResponse_CODE_NO_BLOCK_COLL,
			ErrMsg:      "可变内容集合不存在",
			BaseInfo:    emptyBaseInfo,
			ContentList: emptyList,
		}, nil
	}
	if blockCollItem.Removed {
		return &project_vc_api.GetBlockContentResponse{
			Code:        project_vc_api.GetBlockContentResponse_CODE_NO_BLOCK_COLL,
			ErrMsg:      "可变内容集合不存在",
			BaseInfo:    emptyBaseInfo,
			ContentList: emptyList,
		}, nil
	}
	blockItem, err := project_vc_dao.BlockDao.Get(ctx, req.ProjectId, req.BlockCollId, req.BlockId)
	if err != nil {
		return &project_vc_api.GetBlockContentResponse{
			Code:        project_vc_api.GetBlockContentResponse_CODE_NO_BLOCK,
			ErrMsg:      "可变内容不存在",
			BaseInfo:    emptyBaseInfo,
			ContentList: emptyList,
		}, nil
	}
	if blockItem.Removed {
		return &project_vc_api.GetBlockContentResponse{
			Code:        project_vc_api.GetBlockContentResponse_CODE_NO_BLOCK,
			ErrMsg:      "可变内容不存在",
			BaseInfo:    emptyBaseInfo,
			ContentList: emptyList,
		}, nil
	}
	if req.MaxHistoryCount == 0 {
		req.MaxHistoryCount = 10
	}

	blockInfo := blockItem.ToBlock()
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		blockInfo.AccessToken = blockCollItem.AccessToken
	}
	blockInfo.UpdateUrl = fmt.Sprintf("%s/vc/%s", apiImpl.webAddr, req.BlockId)
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{blockItem.CreateUserId})
	if err != nil {
		return nil, err
	}
	if len(memberInfoList) > 0 {
		blockInfo.CreateDisplayName = memberInfoList[0].DisplayName
	}

	contentItemList, err := project_vc_dao.BlockContentDao.List(ctx, req.BlockId, int64(req.MaxHistoryCount))
	if err != nil {
		return nil, err
	}
	contentInfoList := []*project_vc_api.BlockContent{}
	for _, contentItem := range contentItemList {
		contentInfoList = append(contentInfoList, contentItem.ToBlockContent())
	}
	return &project_vc_api.GetBlockContentResponse{
		Code:              project_vc_api.GetBlockContentResponse_CODE_OK,
		BlockId:           blockInfo.BlockId,
		BaseInfo:          blockInfo.BaseInfo,
		BlockCollId:       blockInfo.BlockCollId,
		ProjectId:         blockInfo.ProjectId,
		CreateTime:        blockInfo.CreateTime,
		UpdateTime:        blockInfo.UpdateTime,
		CreateUserId:      blockInfo.CreateUserId,
		CreateDisplayName: blockInfo.CreateDisplayName,
		ContentList:       contentInfoList,
	}, nil
}
