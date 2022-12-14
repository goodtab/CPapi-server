package project_appraise_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_project"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func (apiImpl *ProjectAppraiseApiImpl) addCreateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_appraise_api.CreateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	appraiseId string,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_project.CreateAppraiseEvent{
		AppraiseId: appraiseId,
		Title:      req.BasicInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	eventType := events_api.EVENT_TYPE_EVENT_TYPE_PROJECT
	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	dbSess, err := dao.StartSession()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.BasicInfo.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       eventType,
			EventTime:       nowTime,
			RefType:         refType,
			RefId:           req.BasicInfo.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectAppraiseApiImpl) addUpdateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_appraise_api.UpdateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	appraiseItem *appraise_dao.AppraiseInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_project.UpdateAppraiseEvent{
		AppraiseId: req.AppraiseId,
		OldTitle:   appraiseItem.BasicInfo.Title,
		NewTitle:   req.BasicInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	eventType := events_api.EVENT_TYPE_EVENT_TYPE_PROJECT
	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	dbSess, err := dao.StartSession()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.BasicInfo.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       eventType,
			EventTime:       nowTime,
			RefType:         refType,
			RefId:           req.BasicInfo.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectAppraiseApiImpl) addRemoveEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	appraiseItem *appraise_dao.AppraiseInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_project.RemoveAppraiseEvent{
		AppraiseId: appraiseItem.AppraiseId,
		Title:      appraiseItem.BasicInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	eventType := events_api.EVENT_TYPE_EVENT_TYPE_PROJECT
	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	dbSess, err := dao.StartSession()
	if err != nil {
		fmt.Println(err)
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
			EventType:       eventType,
			EventTime:       nowTime,
			RefType:         refType,
			RefId:           projectItem.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
