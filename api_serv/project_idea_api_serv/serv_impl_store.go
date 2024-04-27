//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_idea_api_serv

import (
	"context"
	"fmt"
	"math"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/idea_store_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_idea"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectIdeaApiImpl) getStoreFromGlobal(servAddr, ideaStoreId string) (*idea_dao.IdeaStoreDbItem, error) {
	conn, err := utils.ConnGrpc(servAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client := idea_store_api.NewIdeaStoreApiClient(conn)
	resp, err := client.GetStore(ctx, &idea_store_api.GetStoreRequest{
		IdeaStoreId: ideaStoreId,
	})
	if err != nil {
		return nil, err
	}
	if resp.Code != idea_store_api.GetStoreResponse_CODE_OK {
		return nil, fmt.Errorf(resp.ErrMsg)
	}
	return &idea_dao.IdeaStoreDbItem{
		IdeaStoreId: resp.Store.IdeaStoreId,
		StoreCateId: resp.Store.StoreCateId,
		Name:        resp.Store.Name,
		Weight:      resp.Store.Weight,
		IdeaCount:   resp.Store.IdeaCount,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) listIdeaFromGlobal(servAddr, ideaStoreId string) ([]*idea_dao.IdeaInStoreDbItem, error) {
	conn, err := utils.ConnGrpc(servAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client := idea_store_api.NewIdeaStoreApiClient(conn)
	resp, err := client.ListIdea(ctx, &idea_store_api.ListIdeaRequest{
		ListParam: &idea_store_api.ListIdeaParam{
			FilterByStoreId: true,
			StoreId:         ideaStoreId,
		},
		Offset: 0,
		Limit:  math.MaxUint32,
	})
	if err != nil {
		return nil, err
	}
	if resp.Code != idea_store_api.ListIdeaResponse_CODE_OK {
		return nil, fmt.Errorf(resp.ErrMsg)
	}
	retList := []*idea_dao.IdeaInStoreDbItem{}
	nowTime := time.Now().UnixNano() / 1e6
	for index, idea := range resp.IdeaList {
		retList = append(retList, &idea_dao.IdeaInStoreDbItem{
			IdeaId: idea.IdeaId,
			BasicInfo: idea_dao.BasicIdeaDbItem{
				Title:       idea.BasicInfo.Title,
				Content:     idea.BasicInfo.Content,
				KeywordList: idea.BasicInfo.KeywordList,
			},
			IdeaStoreId: idea.IdeaStoreId,
			TimeStamp:   nowTime + int64(index),
		})
	}
	return retList, nil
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

	var storeItem *idea_dao.IdeaStoreDbItem
	var ideaInStoreItemList []*idea_dao.IdeaInStoreDbItem
	if req.GlobalServerAddr == "" {
		storeItem, err = idea_dao.IdeaStoreDao.Get(ctx, req.IdeaStoreId)
		if err != nil {
			return &project_idea_api.ImportStoreResponse{
				Code:   project_idea_api.ImportStoreResponse_CODE_NO_STORE,
				ErrMsg: "知识点仓库不存在",
			}, nil
		}

		ideaInStoreItemList, err = idea_dao.StoreIdeaDao.List(ctx, &idea_store_api.ListIdeaParam{
			FilterByStoreId: true,
			StoreId:         req.IdeaStoreId,
		}, 0, math.MaxInt64, 1)
		if err != nil {
			return nil, err
		}
	} else {
		storeItem, err = apiImpl.getStoreFromGlobal(req.GlobalServerAddr, req.IdeaStoreId)
		if err != nil {
			return &project_idea_api.ImportStoreResponse{
				Code:   project_idea_api.ImportStoreResponse_CODE_NO_STORE,
				ErrMsg: "知识点仓库不存在",
			}, nil
		}
		ideaInStoreItemList, err = apiImpl.listIdeaFromGlobal(req.GlobalServerAddr, req.IdeaStoreId)
		if err != nil {
			return nil, err
		}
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
				CreateTime:    ideaInStoreItem.TimeStamp,
				UpdateTime:    ideaInStoreItem.TimeStamp,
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
