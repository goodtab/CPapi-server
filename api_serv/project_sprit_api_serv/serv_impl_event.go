package project_sprit_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_sprit"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
)

func (apiImpl *ProjectSpritApiImpl) addLinkDocEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
	entryItem *project_entry_dao.EntryInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.LinkDocEvent{
		SpritId:    spritItem.SpritId,
		SpritTitle: spritItem.BasicInfo.Title,
		DocId:      entryItem.EntryId,
		DocTitle:   entryItem.EntryTitle,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	eventTime := time.Now().UnixNano() / 1e6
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
			ProjectId:       spritItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SPRIT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SPRIT,
			RefId:           spritItem.SpritId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectSpritApiImpl) addCancelLinkDocEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
	entryItem *project_entry_dao.EntryInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.CancelLinkDocEvent{
		SpritId:    spritItem.SpritId,
		SpritTitle: spritItem.BasicInfo.Title,
		DocId:      entryItem.EntryId,
		DocTitle:   entryItem.EntryTitle,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	eventTime := time.Now().UnixNano() / 1e6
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
			ProjectId:       spritItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SPRIT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SPRIT,
			RefId:           spritItem.SpritId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
