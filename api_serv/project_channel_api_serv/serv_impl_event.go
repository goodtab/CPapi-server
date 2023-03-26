package project_channel_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_project"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

func (apiImpl *ProjectChannelApiImpl) addCreateEvent(
	req *project_channel_api.CreateRequest,
	channelId, userId, displayName, projectName string,
	nowTime int64) {
	eventData, err := anypb.New(&events_project.CreateChannelEvent{
		ChannelId:   channelId,
		ChannelName: req.BasicInfo.ChannelName,
		PubChannel:  req.BasicInfo.PubChannel,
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
			UserId:          userId,
			UserDisplayName: displayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           channelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectChannelApiImpl) addUpdateEvent(
	req *project_channel_api.UpdateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	channelItem *channel_dao.ChannelInfoDbItem,
	userId, displayName string) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.UpdateChannelEvent{
		OldChannelName: channelItem.BasicInfo.ChannelName,
		OldPubChannel:  channelItem.BasicInfo.PubChannel,
		NewChannelName: req.BasicInfo.ChannelName,
		NewPubChannel:  req.BasicInfo.PubChannel,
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
			UserId:          userId,
			UserDisplayName: displayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       eventTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           req.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectChannelApiImpl) addOpenEvent(
	sessionItem *dao.SessionDbItem,
	req *project_channel_api.OpenRequest,
	projectItem *project_dao.ProjectInfoDbItem, channelItem *channel_dao.ChannelInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.OpenChannelEvent{
		ChannelId:   req.ChannelId,
		ChannelName: channelItem.BasicInfo.ChannelName,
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
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           req.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectChannelApiImpl) addCloseEvent(
	sessionItem *dao.SessionDbItem,
	req *project_channel_api.CloseRequest,
	projectItem *project_dao.ProjectInfoDbItem, channelItem *channel_dao.ChannelInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.CloseChannelEvent{
		ChannelId:   req.ChannelId,
		ChannelName: channelItem.BasicInfo.ChannelName,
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
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           req.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectChannelApiImpl) addRemoveByAdminEvent(
	sessionItem *dao.SessionDbItem,
	req *project_channel_api.RemoveByAdminRequest,
	projectItem *project_dao.ProjectInfoDbItem, channelItem *channel_dao.ChannelInfoDbItem) {
	eventTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.RemoveChannelEvent{
		ChannelId:   req.ChannelId,
		ChannelName: channelItem.BasicInfo.ChannelName,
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
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           req.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectChannelApiImpl) addAddMemberEvent(
	sessionItem *dao.SessionDbItem,
	req *project_channel_api.AddMemberRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	channelInfo *channel_dao.ChannelInfoDbItem,
	userItem *user_dao.UserInfoDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_project.AddChannelMemberEvent{
		ChannelId:         req.ChannelId,
		ChannelName:       channelInfo.BasicInfo.ChannelName,
		MemberUserId:      req.MemberUserId,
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
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           req.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectChannelApiImpl) addRemoveMemberEvent(
	sessionItem *dao.SessionDbItem,
	req *project_channel_api.RemoveMemberRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	channelInfo *channel_dao.ChannelInfoDbItem,
	userItem *user_dao.UserInfoDbItem) {
	nowTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.RemoveChannelMemberEvent{
		ChannelId:         req.ChannelId,
		ChannelName:       channelInfo.BasicInfo.ChannelName,
		MemberUserId:      req.MemberUserId,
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
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_PROJECT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           req.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectChannelApiImpl) addWatchChannelEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	channelInfo *channel_dao.ChannelInfoDbItem,
) {
	nowTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.WatchChannelEvent{
		ChannelId:   channelInfo.ChannelId,
		ChannelName: channelInfo.BasicInfo.ChannelName,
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
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           channelInfo.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectChannelApiImpl) addUnWatchChannelEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	channelInfo *channel_dao.ChannelInfoDbItem,
) {
	nowTime := time.Now().UnixNano() / 1e6
	eventData, err := anypb.New(&events_project.UnWatchChannelEvent{
		ChannelId:   channelInfo.ChannelId,
		ChannelName: channelInfo.BasicInfo.ChannelName,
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
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_CHANNEL,
			RefId:           channelInfo.ChannelId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
