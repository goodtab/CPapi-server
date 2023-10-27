package project_watch_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_project"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_watch_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func (apiImpl *ProjectWatchApiImpl) addWatchEvent(
	sessionItem *dao.SessionDbItem,
	req *project_watch_api.WatchRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	title string, nowTime int64) {
	eventData, err := anypb.New(&events_project.WatchEvent{
		TargetType:  uint32(req.TargetType),
		TargetId:    req.TargetId,
		TargetTitle: title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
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

func (apiImpl *ProjectWatchApiImpl) addUnwatchEvent(
	sessionItem *dao.SessionDbItem,
	req *project_watch_api.UnwatchRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	title string, nowTime int64) {
	eventData, err := anypb.New(&events_project.UnwatchEvent{
		TargetType:  uint32(req.TargetType),
		TargetId:    req.TargetId,
		TargetTitle: title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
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
