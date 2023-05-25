package project_requirement_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_requirement"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
)

func (apiImpl *ProjectRequirementApiImpl) addCreateCateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_requirement_api.CreateCateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateId string, nowTime int64) {
	eventData, err := anypb.New(&events_requirement.CreateCateEvent{
		CateId:   cateId,
		CateName: req.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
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

func (apiImpl *ProjectRequirementApiImpl) addUpdateCateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_requirement_api.UpdateCateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_requirement.UpdateCateEvent{
		CateId:      req.CateId,
		OldCateName: cateItem.CateName,
		NewCateName: req.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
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

func (apiImpl *ProjectRequirementApiImpl) addRemoveCateEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_requirement.RemoveCateEvent{
		CateId:   cateItem.CateId,
		CateName: cateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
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

func (apiImpl *ProjectRequirementApiImpl) addCreateRequirementEvent(
	sessionItem *dao.SessionDbItem,
	req *project_requirement_api.CreateRequirementRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem,
	requirementId string, nowTime int64) {
	eventData, err := anypb.New(&events_requirement.CreateRequirementEvent{
		RequirementId: requirementId,
		Title:         req.BaseInfo.Title,
		CateId:        cateItem.CateId,
		CateName:      cateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           requirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addUpdateRequirementEvent(
	sessionItem *dao.SessionDbItem,
	req *project_requirement_api.UpdateRequirementRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.UpdateRequirementEvent{
		RequirementId: req.RequirementId,
		OldTitle:      reqItem.BaseInfo.Title,
		NewTitle:      req.BaseInfo.Title,
		CateId:        cateItem.CateId,
		CateName:      cateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           req.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addUpdateTagEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64,
	oldTagList, newTagList []*events_requirement.TagInfo) {
	eventData, err := anypb.New(&events_requirement.UpdateTagEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
		CateId:        cateItem.CateId,
		CateName:      cateItem.CateName,
		OldTagList:    oldTagList,
		NewTagList:    newTagList,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addSetRequirementCateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_requirement_api.SetRequirementCateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	oldCateItem *requirement_dao.CateInfoDbItem,
	newCateItem *requirement_dao.CateInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.SetRequirementCateEvent{
		RequirementId: req.RequirementId,
		Title:         reqItem.BaseInfo.Title,
		OldCateId:     oldCateItem.CateId,
		OldCateName:   oldCateItem.CateName,
		NewCateId:     newCateItem.CateId,
		NewCateName:   newCateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           req.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addRemoveRequirementEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.RemoveRequirementEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
		CateId:        cateItem.CateId,
		CateName:      cateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addCloseRequirementEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.CloseRequirementEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addOpenRequirementEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.OpenRequirementEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addSetKanoInfoEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.SetKanoInfoEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addSetFourQInfoEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.SetFourQInfoEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addLinkIssueEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	issueItem *issue_dao.IssueInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.LinkIssueEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
		CateId:        cateItem.CateId,
		CateName:      cateItem.CateName,
		IssueId:       issueItem.IssueId,
		IssueTitle:    issueItem.BasicInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectRequirementApiImpl) addUnlinkIssueEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *requirement_dao.CateInfoDbItem,
	reqItem *requirement_dao.RequirementInfoDbItem,
	issueItem *issue_dao.IssueInfoDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_requirement.UnlinkIssueEvent{
		RequirementId: reqItem.RequirementId,
		Title:         reqItem.BaseInfo.Title,
		CateId:        cateItem.CateId,
		CateName:      cateItem.CateName,
		IssueId:       issueItem.IssueId,
		IssueTitle:    issueItem.BasicInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_REQUIRE_MENT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_REQUIRE_MENT,
			RefId:           reqItem.RequirementId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
