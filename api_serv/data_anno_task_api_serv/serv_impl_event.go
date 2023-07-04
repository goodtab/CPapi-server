package data_anno_task_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_data_anno"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

func (apiImpl *DataAnnoTaskApiImpl) addAddAnnoMemberEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	annoProjectItem *data_anno_dao.AnnoProjectInfoDbItem,
	userItem *user_dao.UserInfoDbItem) {
	eventData, err := anypb.New(&events_data_anno.AddAnnoMemberEvent{
		AnnoProjectId:     annoProjectItem.AnnoProjectId,
		AnnoProjectName:   annoProjectItem.BaseInfo.Name,
		MemberUserId:      userItem.UserId,
		MemberDisplayName: userItem.BasicInfo.DisplayName,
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

func (apiImpl *DataAnnoTaskApiImpl) addRemoveAnnoMemberEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	annoProjectItem *data_anno_dao.AnnoProjectInfoDbItem,
	userItem *user_dao.UserInfoDbItem) {
	eventData, err := anypb.New(&events_data_anno.RemoveAnnoMemberEvent{
		AnnoProjectId:     annoProjectItem.AnnoProjectId,
		AnnoProjectName:   annoProjectItem.BaseInfo.Name,
		MemberUserId:      userItem.UserId,
		MemberDisplayName: userItem.BasicInfo.DisplayName,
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
