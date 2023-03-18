package project_idea_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_idea"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_idea_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/idea_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func (apiImpl *ProjectIdeaApiImpl) addCreateTagEvent(
	sessionItem *dao.SessionDbItem,
	req *project_idea_api.CreateTagRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	tagId string, nowTime int64) {
	eventData, err := anypb.New(&events_idea.CreateTagEvent{
		TagId:   tagId,
		TagName: req.BasicInfo.TagName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           req.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addUpdateTagEvent(
	sessionItem *dao.SessionDbItem,
	req *project_idea_api.UpdateTagRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	tagItem *idea_dao.IdeaTagDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.UpdateTagEvent{
		TagId:      req.TagId,
		OldTagName: tagItem.BasicInfo.TagName,
		NewTagName: req.BasicInfo.TagName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           req.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addRemoveTagEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	tagItem *idea_dao.IdeaTagDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.RemoveTagEvent{
		TagId:   tagItem.TagId,
		TagName: tagItem.BasicInfo.TagName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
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

func (apiImpl *ProjectIdeaApiImpl) addCreateIdeaEvent(
	sessionItem *dao.SessionDbItem,
	req *project_idea_api.CreateIdeaRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	tagItemList []*idea_dao.IdeaTagDbItem,
	ideaId string, nowTime int64) {
	tagList := []*events_idea.IdeaTag{}
	for _, tagItem := range tagItemList {
		tagList = append(tagList, &events_idea.IdeaTag{
			TagId:   tagItem.TagId,
			TagName: tagItem.BasicInfo.TagName,
		})
	}
	eventData, err := anypb.New(&events_idea.CreateIdeaEvent{
		IdeaId:      ideaId,
		Title:       req.BasicInfo.Title,
		TagList:     tagList,
		KeywordList: req.BasicInfo.KeywordList,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addUpateIdeaContentEvent(
	sessionItem *dao.SessionDbItem,
	req *project_idea_api.UpdateIdeaContentRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem,
	nowTime int64) {

	eventData, err := anypb.New(&events_idea.UpdateIdeaContentEvent{
		IdeaId:   req.IdeaId,
		OldTitle: ideaItem.BasicInfo.Title,
		NewTitle: req.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           req.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addUpdateIdeaTagEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	oldTagItemList []*idea_dao.IdeaTagDbItem,
	newTagItemList []*idea_dao.IdeaTagDbItem,
	ideaItem *idea_dao.IdeaDbItem, nowTime int64) {
	oldTagList := []*events_idea.IdeaTag{}
	for _, tagItem := range oldTagItemList {
		oldTagList = append(oldTagList, &events_idea.IdeaTag{
			TagId:   tagItem.TagId,
			TagName: tagItem.BasicInfo.TagName,
		})
	}
	newTagList := []*events_idea.IdeaTag{}
	for _, tagItem := range newTagItemList {
		newTagList = append(newTagList, &events_idea.IdeaTag{
			TagId:   tagItem.TagId,
			TagName: tagItem.BasicInfo.TagName,
		})
	}
	eventData, err := anypb.New(&events_idea.UpdateIdeaTagEvent{
		IdeaId:     ideaItem.IdeaId,
		Title:      ideaItem.BasicInfo.Title,
		OldTagList: oldTagList,
		NewTagList: newTagList,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addUpdateIdeaKeywordEvent(
	sessionItem *dao.SessionDbItem,
	req *project_idea_api.UpdateIdeaKeywordRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.UpdateIdeaKeywordEvent{
		IdeaId:         ideaItem.IdeaId,
		Title:          ideaItem.BasicInfo.Title,
		OldKeywordList: ideaItem.BasicInfo.KeywordList,
		NewKeywordList: req.KeywordList,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addLockIdeaEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.LockIdeaEvent{
		IdeaId: ideaItem.IdeaId,
		Title:  ideaItem.BasicInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addUnlockIdeaEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.UnlockIdeaEvent{
		IdeaId: ideaItem.IdeaId,
		Title:  ideaItem.BasicInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addRemoveIdeaEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.RemoveIdeaEvent{
		IdeaId: ideaItem.IdeaId,
		Title:  ideaItem.BasicInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addSetAppraiseEvent(
	sessionItem *dao.SessionDbItem,
	req *project_idea_api.SetAppraiseRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_idea.SetAppraiseEvent{
		IdeaId:       ideaItem.IdeaId,
		Title:        ideaItem.BasicInfo.Title,
		AppriaseType: uint32(req.AppraiseType),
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectIdeaApiImpl) addCancelAppraiseEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	ideaItem *idea_dao.IdeaDbItem,
	appraiseItem *idea_dao.AppraiseDbItem,
	nowTime int64) {
	eventData, err := anypb.New(&events_idea.CancelAppraiseEvent{
		IdeaId:       ideaItem.IdeaId,
		Title:        ideaItem.BasicInfo.Title,
		AppriaseType: appraiseItem.AppraiseType,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_IDEA,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_IDEA,
			RefId:           ideaItem.IdeaId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
