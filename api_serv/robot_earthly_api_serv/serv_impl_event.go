package robot_earthly_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_earthly"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func (apiImpl *RobotEarthlyApiImpl) addAddRepoEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_earthly_api.AddRepoRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	repoId string,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_earthly.AddRepoEvent{
		RepoId:  repoId,
		RepoUrl: req.BasicInfo.RepoUrl,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_EARTHLY,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REPO,
			RefId:           repoId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotEarthlyApiImpl) addRemoveRepoEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	repoItem *earthly_dao.RepoInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_earthly.RemoveRepoEvent{
		RepoId:  repoItem.RepoId,
		RepoUrl: repoItem.BasicInfo.RepoUrl,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_EARTHLY,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REPO,
			RefId:           repoItem.RepoId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotEarthlyApiImpl) addCreateActionEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_earthly_api.CreateActionRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	repoItem *earthly_dao.RepoInfoDbItem,
	actionId string,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_earthly.CreateActionEvent{
		RepoId:     repoItem.RepoId,
		RepoUrl:    repoItem.BasicInfo.RepoUrl,
		ActionId:   actionId,
		ActionName: req.BasicInfo.ActionName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_EARTHLY,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REPO,
			RefId:           repoItem.RepoId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotEarthlyApiImpl) addUpdateActionEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_earthly_api.UpdateActionRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	repoItem *earthly_dao.RepoInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_earthly.UpdateActionEvent{
		RepoId:     repoItem.RepoId,
		RepoUrl:    repoItem.BasicInfo.RepoUrl,
		ActionId:   req.ActionId,
		ActionName: req.BasicInfo.ActionName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_EARTHLY,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REPO,
			RefId:           repoItem.RepoId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotEarthlyApiImpl) addRemoveActionEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	repoItem *earthly_dao.RepoInfoDbItem,
	actionItem *earthly_dao.ActionInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_earthly.RemoveActionEvent{
		RepoId:     repoItem.RepoId,
		RepoUrl:    repoItem.BasicInfo.RepoUrl,
		ActionId:   actionItem.ActionId,
		ActionName: actionItem.BasicInfo.ActionName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_EARTHLY,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REPO,
			RefId:           repoItem.RepoId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotEarthlyApiImpl) addExecEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_earthly_api.ExecActionRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	repoItem *earthly_dao.RepoInfoDbItem,
	actionItem *earthly_dao.ActionInfoDbItem,
	execId string,
	nowTime int64,
) {
	paramList := []*events_earthly.Param{}
	for _, p := range req.ParamList {
		paramList = append(paramList, &events_earthly.Param{
			Name:  p.Name,
			Value: p.Value,
		})
	}
	eventData, err := anypb.New(&events_earthly.ExecEvent{
		ExecId:     execId,
		RepoId:     repoItem.RepoId,
		RepoUrl:    repoItem.BasicInfo.RepoUrl,
		ActionId:   actionItem.ActionId,
		ActionName: actionItem.BasicInfo.ActionName,
		Branch:     req.Branch,
		ParamList:  paramList,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_EARTHLY,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REPO,
			RefId:           repoItem.RepoId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
