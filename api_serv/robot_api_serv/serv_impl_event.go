package robot_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_robot"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/robot_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
)

func (apiImpl *RobotApiImpl) AddCreateEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_api.CreateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	robotId string,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_robot.CreateEvent{
		RobotId:   robotId,
		RobotName: req.BasicInfo.Name,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_ROBOT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ROBOT,
			RefId:           robotId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotApiImpl) AddUpdateEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_api.UpdateBasicInfoRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	robotItem *robot_dao.RobotInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_robot.UpdateEvent{
		RobotId:      req.RobotId,
		OldRobotName: robotItem.BasicInfo.Name,
		NewRobotname: req.BasicInfo.Name,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_ROBOT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ROBOT,
			RefId:           req.RobotId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotApiImpl) AddRemoveEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	robotItem *robot_dao.RobotInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_robot.RemoveEvent{
		RobotId:   robotItem.RobotId,
		RobotName: robotItem.BasicInfo.Name,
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
			ProjectId:       robotItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_ROBOT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ROBOT,
			RefId:           robotItem.RobotId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotApiImpl) AddAddAccessUserEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_api.AddAccessUserRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	robotItem *robot_dao.RobotInfoDbItem,
	memberInfo api_common.CommonMemberInfo,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_robot.AddAccessUserEvent{
		RobotId:           robotItem.RobotId,
		RobotName:         robotItem.BasicInfo.Name,
		MemberUserId:      memberInfo.MemberUserId,
		MemberDisplayName: memberInfo.DisplayName,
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
			ProjectId:       robotItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_ROBOT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ROBOT,
			RefId:           robotItem.RobotId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotApiImpl) AddRemoveAccessUserEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_api.RemoveAccessUserRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	robotItem *robot_dao.RobotInfoDbItem,
	memberInfo api_common.CommonMemberInfo,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_robot.RemoveAccessUserEvent{
		RobotId:           robotItem.RobotId,
		RobotName:         robotItem.BasicInfo.Name,
		MemberUserId:      memberInfo.MemberUserId,
		MemberDisplayName: memberInfo.DisplayName,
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
			ProjectId:       robotItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_ROBOT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ROBOT,
			RefId:           robotItem.RobotId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotApiImpl) AddRenewTokenEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	robotItem *robot_dao.RobotInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_robot.RenewTokenEvent{
		RobotId:   robotItem.RobotId,
		RobotName: robotItem.BasicInfo.Name,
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
			ProjectId:       robotItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_ROBOT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_ROBOT,
			RefId:           robotItem.RobotId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
