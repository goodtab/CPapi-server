package project_idea_api_serv

import (
	"context"
	"math"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_idea"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectIdeaApiImpl) ListStoreCate(ctx context.Context, req *project_idea_api.ListStoreCateRequest) (*project_idea_api.ListStoreCateResponse, error) {
	cateItemList, err := idea_dao.IdeaStoreCateDao.List(ctx)
	if err != nil {
		return nil, err
	}

	cateList := []*project_idea_api.IdeaStoreCate{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToIdeaStoreCate())
	}

	return &project_idea_api.ListStoreCateResponse{
		Code:     project_idea_api.ListStoreCateResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) ListStore(ctx context.Context, req *project_idea_api.ListStoreRequest) (*project_idea_api.ListStoreResponse, error) {
	if req.FilterByStoreCateId {
		exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_idea_api.ListStoreResponse{
				Code:      project_idea_api.ListStoreResponse_CODE_NO_STORE_CATE,
				ErrMsg:    "知识点仓库分类不存在",
				StoreList: []*project_idea_api.IdeaStore{},
			}, nil
		}
	}

	storeItemList, err := idea_dao.IdeaStoreDao.List(ctx, req.FilterByStoreCateId, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	storeList := []*project_idea_api.IdeaStore{}
	for _, storeItem := range storeItemList {
		storeList = append(storeList, storeItem.ToIdeaStore())
	}

	return &project_idea_api.ListStoreResponse{
		Code:      project_idea_api.ListStoreResponse_CODE_OK,
		StoreList: storeList,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) ImportStore(ctx context.Context, req *project_idea_api.ImportStoreRequest) (*project_idea_api.ImportStoreResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.ImportStoreResponse{
			Code:   project_idea_api.ImportStoreResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.ImportStoreResponse{
			Code:   project_idea_api.ImportStoreResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.ImportStoreResponse{
			Code:   project_idea_api.ImportStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.ImportStoreResponse{
			Code:   project_idea_api.ImportStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_idea_api.ImportStoreResponse{
			Code:   project_idea_api.ImportStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	storeItem, err := idea_dao.IdeaStoreDao.Get(ctx, req.IdeaStoreId)
	if err != nil {
		return &project_idea_api.ImportStoreResponse{
			Code:   project_idea_api.ImportStoreResponse_CODE_NO_STORE,
			ErrMsg: "知识点仓库不存在",
		}, nil
	}

	ideaInStoreItemList, err := idea_dao.StoreIdeaDao.List(ctx, &project_idea_api.ListIdeaParam{
		FilterByGroupOrStoreId: true,
		GroupOrStoreId:         req.IdeaStoreId,
	}, 0, math.MaxInt64)
	if err != nil {
		return nil, err
	}
	tmpKeywordMap := map[string]bool{}
	for _, ideaInStoreItem := range ideaInStoreItemList {
		for _, keyword := range ideaInStoreItem.BasicInfo.KeywordList {
			tmpKeywordMap[keyword] = true
		}

	}

	ideaGroupId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaGroupDao.Insert(sessCtx, &idea_dao.IdeaGroupDbItem{
			IdeaGroupId:  ideaGroupId,
			Name:         storeItem.Name,
			ProjectId:    req.ProjectId,
			Weight:       storeItem.Weight,
			IdeaCount:    storeItem.IdeaCount,
			CreateUserId: sessionItem.UserId,
			UpdateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		for _, ideaInStoreItem := range ideaInStoreItemList {
			err = idea_dao.IdeaDao.Insert(sessCtx, &idea_dao.IdeaDbItem{
				IdeaId:        uuid.NewString(),
				ProjectId:     req.ProjectId,
				BasicInfo:     ideaInStoreItem.BasicInfo,
				AgreeValue:    0,
				AgreeCount:    0,
				DisagreeCount: 0,
				CreateUserId:  sessionItem.UserId,
				UpdateUserId:  sessionItem.UserId,
				CreateTime:    nowTime,
				UpdateTime:    nowTime,
				IdeaGroupId:   ideaGroupId,
				IdeaPerm: idea_dao.IdeaPermDbItem{
					UpdateForAll:          true,
					ExtraUpdateUserIdList: []string{},
				},
			})
			if err != nil {
				return nil, err
			}
		}
		return &project_idea_api.ImportStoreResponse{
			Code: project_idea_api.ImportStoreResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	go apiImpl.addImportIdeaEvent(sessionItem, projectItem, ideaGroupId, storeItem.Name, storeItem.IdeaCount, nowTime)
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_idea.CreateGroupNotice{
		ProjectId: req.ProjectId,
	})
	newKeywordList := []string{}
	for keyword := range tmpKeywordMap {
		newKeywordList = append(newKeywordList, keyword)
	}
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_idea.KeywordChangeNotice{
		ProjectId:         req.ProjectId,
		AddKeywordList:    newKeywordList,
		RemoveKeywordList: []string{},
	})
	return ret.(*project_idea_api.ImportStoreResponse), nil
}
