package api_common

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/server/api-server/dao/event_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/events_subscribe"
)

func AddEvent(ctx context.Context, event *events_api.Event, skipUserIndex bool, eventSourceId, sourceUserName string) error {
	//写入event
	eventData, err := proto.Marshal(event.EventData)
	if err != nil {
		return err
	}
	err = event_dao.EventInfoDao.Insert(ctx, &event_dao.EventInfoDbItem{
		EventId:   event.EventId,
		EventData: eventData,
	})
	if err != nil {
		return err
	}
	//更新project index
	if event.ProjectId != "" {
		err = event_dao.ProjectEventIndexDao.Insert(ctx, &event_dao.ProjectEventIndexDbItem{
			ProjectId:       event.ProjectId,
			ProjectName:     event.ProjectName,
			UserId:          event.UserId,
			UserDisplayName: event.UserDisplayName,
			EventId:         event.EventId,
			EventSourceId:   eventSourceId,
			SourceUserName:  sourceUserName,
			EventType:       uint32(event.EventType),
			RefType:         uint32(event.RefType),
			RefId:           event.RefId,
			EventTime:       event.EventTime,
		})
		if err != nil {
			return err
		}
		go func() {
			err = events_subscribe.DispatchEvent(event)
			if err != nil {
				fmt.Println(err)
			}
		}()
	}
	//更新user index
	if event.UserId != "" && !skipUserIndex {
		err = event_dao.UserEventIndexDao.Insert(ctx, &event_dao.UserEventIndexDbItem{
			UserId:          event.UserId,
			UserDisplayName: event.UserDisplayName,
			ProjectId:       event.ProjectId,
			ProjectName:     event.ProjectName,
			EventId:         event.EventId,
			EventType:       uint32(event.EventType),
			EventTime:       event.EventTime,
			EventSourceId:   eventSourceId,
			SourceUserName:  sourceUserName,
		})
		if err != nil {
			return err
		}
	}
	eventTime := time.Unix(event.EventTime/1e3, 0)
	//更新project day status
	day := eventTime.Year()*10000 + int(eventTime.Month())*100 + eventTime.Day()
	if event.ProjectId != "" {
		memberUserIdList := []string{""}
		if event.UserId != "" {
			memberUserIdList = append(memberUserIdList, event.UserId)
		}
		for _, memberUserId := range memberUserIdList {
			exist, err := event_dao.ProjectDayEventStatusDao.Exist(ctx, event.ProjectId, memberUserId, uint32(day), event.EventType)
			if err != nil {
				return err
			}
			if !exist {
				err = event_dao.ProjectDayEventStatusDao.Insert(ctx, &event_dao.ProjectDayEventStatusItemDbItem{
					ProjectId:    event.ProjectId,
					MemberUserId: memberUserId,
					Day:          uint32(day),
					EventType:    int32(event.EventType),
				})
				if err != nil {
					return err
				}
			}
			err = event_dao.ProjectDayEventStatusDao.Inc(ctx, event.ProjectId, memberUserId, uint32(day), int32(event.EventType))
			if err != nil {
				return err
			}
		}
	}
	//更新user day status
	if event.UserId != "" && !skipUserIndex {
		exist, err := event_dao.UserDayEventStatusDao.Exist(ctx, event.UserId, uint32(day), event.EventType)
		if err != nil {
			return err
		}
		if !exist {
			err = event_dao.UserDayEventStatusDao.Insert(ctx, &event_dao.UserDayEventStatusItemDbItem{
				UserId:    event.UserId,
				Day:       uint32(day),
				EventType: int32(event.EventType),
			})
			if err != nil {
				return err
			}
		}
		err = event_dao.UserDayEventStatusDao.Inc(ctx, event.UserId, uint32(day), int32(event.EventType))
		if err != nil {
			return err
		}
	}
	//更新last event id
	if event.UserId != "" && !skipUserIndex {
		err = project_dao.MemberInfoDao.SetLastEventId(ctx, event.ProjectId, event.UserId, event.EventId)
		if err != nil {
			return err
		}
	}
	if event.ProjectId != "" {
		//发送通知
		if !skipUserIndex { //特殊事件不做处理
			go func() {
				//延迟200ms发送
				time.Sleep(200 * time.Millisecond)
				newCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				SendNoticeToProjectScope(newCtx, event.ProjectId, &notices_project.NewEventNotice{
					ProjectId:    event.ProjectId,
					MemberUserId: event.UserId,
					EventId:      event.EventId,
				})
			}()
		}
	}
	return nil
}
