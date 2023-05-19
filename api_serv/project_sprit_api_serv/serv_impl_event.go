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
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
)

func (apiImpl *ProjectSpritApiImpl) addCreateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_sprit_api.CreateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	spritId string, nowTime int64) {
	eventData, err := anypb.New(&events_sprit.CreateEvent{
		SpritId:   spritId,
		Title:     req.BasicInfo.Title,
		StartTime: req.BasicInfo.StartTime,
		EndTime:   req.BasicInfo.EndTime,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SPRIT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SPRIT,
			RefId:           spritId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectSpritApiImpl) addUpdateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_sprit_api.UpdateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_sprit.UpdateEvent{
		SpritId:      req.SpritId,
		OldTitle:     spritItem.BasicInfo.Title,
		NewTitle:     req.BasicInfo.Title,
		OldStartTime: spritItem.BasicInfo.StartTime,
		NewStartTime: req.BasicInfo.StartTime,
		OldEndTime:   spritItem.BasicInfo.EndTime,
		NewEndTime:   req.BasicInfo.EndTime,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SPRIT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SPRIT,
			RefId:           req.SpritId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectSpritApiImpl) addRemoveEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.RemoveEvent{
		SpritId:   spritItem.SpritId,
		Title:     spritItem.BasicInfo.Title,
		StartTime: spritItem.BasicInfo.StartTime,
		EndTime:   spritItem.BasicInfo.EndTime,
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

func (apiImpl *ProjectSpritApiImpl) addWatchEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.WatchEvent{
		SpritId:   spritItem.SpritId,
		Title:     spritItem.BasicInfo.Title,
		StartTime: spritItem.BasicInfo.StartTime,
		EndTime:   spritItem.BasicInfo.EndTime,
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

func (apiImpl *ProjectSpritApiImpl) addUnWatchEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.UnWatchEvent{
		SpritId:   spritItem.SpritId,
		Title:     spritItem.BasicInfo.Title,
		StartTime: spritItem.BasicInfo.StartTime,
		EndTime:   spritItem.BasicInfo.EndTime,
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

func (apiImpl *ProjectSpritApiImpl) addLinkDocEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_sprit.LinkDocEvent{
		SpritId:    spritItem.SpritId,
		SpritTitle: spritItem.BasicInfo.Title,
		DocId:      docItem.DocId,
		DocTitle:   docItem.BaseInfo.Title,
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
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_sprit.CancelLinkDocEvent{
		SpritId:    spritItem.SpritId,
		SpritTitle: spritItem.BasicInfo.Title,
		DocId:      docItem.DocId,
		DocTitle:   docItem.BaseInfo.Title,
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

func (apiImpl *ProjectSpritApiImpl) addLinkChannelEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
	chanItem *channel_dao.ChannelInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.LinkChannelEvent{
		SpritId:      spritItem.SpritId,
		SpritTitle:   spritItem.BasicInfo.Title,
		ChannelId:    chanItem.ChannelId,
		ChannelTitle: chanItem.BasicInfo.ChannelName,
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

func (apiImpl *ProjectSpritApiImpl) addCancelLinkChannelEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	spritItem *issue_dao.SpritInfoDbItem,
	chanItem *channel_dao.ChannelInfoDbItem,
) {
	eventData, err := anypb.New(&events_sprit.CancelLinkChannelEvent{
		SpritId:      spritItem.SpritId,
		SpritTitle:   spritItem.BasicInfo.Title,
		ChannelId:    chanItem.ChannelId,
		ChannelTitle: chanItem.BasicInfo.ChannelName,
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
