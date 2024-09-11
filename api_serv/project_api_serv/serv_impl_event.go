//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_api_serv

import (
	"context"
	"fmt"
	"time"

	"atomgit.com/openlinksaas-org/api-server/api_common"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/events/events_project"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/events_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
)

func (apiImpl *ProjectApiImpl) addCreateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_api.CreateRequest,
	projectId string, nowTime int64) {
	eventData, err := anypb.New(&events_project.CreateProjectEvent{})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectId,
			ProjectName:     req.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           projectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectApiImpl) addUpdateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_api.UpdateRequest,
	projectItem *project_dao.ProjectInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.UpdateProjectEvent{
		NewProjectName: req.BasicInfo.ProjectName,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           req.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectApiImpl) addOpenEvent(
	sessionItem *dao.SessionDbItem,
	req *project_api.OpenRequest,
	projectItem *project_dao.ProjectInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.OpenProjectEvent{})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           req.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectApiImpl) addCloseEvent(
	sessionItem *dao.SessionDbItem,
	req *project_api.CloseRequest,
	projectItem *project_dao.ProjectInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.CloseProjectEvent{})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           req.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectApiImpl) addRemoveEvent(
	sessionItem *dao.SessionDbItem,
	req *project_api.RemoveRequest,
	projectItem *project_dao.ProjectInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.RemoveProjectEvent{})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           req.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectApiImpl) addChangeOwnerEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	userItem *user_dao.UserInfoDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_project.ChangeOwnerEvent{
		MemberUserId:      userItem.UserId,
		MemberDisplayName: userItem.BasicInfo.DisplayName,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           projectItem.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
