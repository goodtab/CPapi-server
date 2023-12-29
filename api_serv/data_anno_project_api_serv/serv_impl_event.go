package data_anno_project_api_serv

import (
	"context"
	"fmt"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/data_anno_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/data_anno_project_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/events/events_data_anno"
	"atomgit.com/openlinksaas/proto-gen-go.git/events_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
)

func (apiImpl *DataAnnoProjectApiImpl) addCreateAnnoProjectEvent(
	sessionItem *dao.SessionDbItem,
	req *data_anno_project_api.CreateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	annProjectId string, nowTime int64) {
	eventData, err := anypb.New(&events_data_anno.CreateAnnoProjectEvent{
		AnnoProjectId:   annProjectId,
		AnnoProjectName: req.BaseInfo.Name,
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
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DATA_ANNO,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ANNO_PROJECT,
			RefId:           annProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *DataAnnoProjectApiImpl) addRemoveAnnoProjectEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	annoProjectItem *data_anno_dao.AnnoProjectInfoDbItem) {
	eventData, err := anypb.New(&events_data_anno.RemoveAnnoProjectEvent{
		AnnoProjectId:   annoProjectItem.AnnoProjectId,
		AnnoProjectName: annoProjectItem.BaseInfo.Name,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DATA_ANNO,
			EventTime:       time.Now().UnixNano() / 1e6,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ANNO_PROJECT,
			RefId:           annoProjectItem.AnnoProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
