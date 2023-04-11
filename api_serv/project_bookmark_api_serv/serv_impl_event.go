package project_bookmark_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_bookmark"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_bookmark_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/bookmark_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func (apiImpl *ProjectBookMarkApiImpl) addCreateCateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_bookmark_api.CreateCateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateId string, nowTime int64) {
	eventData, err := anypb.New(&events_bookmark.CreateCateEvent{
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_BOOK_MARK,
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

func (apiImpl *ProjectBookMarkApiImpl) addUpdateCateEvent(
	sessionItem *dao.SessionDbItem,
	req *project_bookmark_api.UpdateCateRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *bookmark_dao.CateInfoDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_bookmark.UpdateCateEvent{
		CateId:      req.CateId,
		OldCateName: cateItem.CateName,
		NewCatename: req.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_BOOK_MARK,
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

func (apiImpl *ProjectBookMarkApiImpl) addRemoveCateEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *bookmark_dao.CateInfoDbItem, nowTime int64) {
	eventData, err := anypb.New(&events_bookmark.RemoveCateEvent{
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_BOOK_MARK,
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

func (apiImpl *ProjectBookMarkApiImpl) addCreateBookMarkEvent(
	sessionItem *dao.SessionDbItem,
	req *project_bookmark_api.CreateBookMarkRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	cateItem *bookmark_dao.CateInfoDbItem,
	bookMarkId string, nowTime int64) {
	eventData, err := anypb.New(&events_bookmark.CreateBookMarkEvent{
		BookMarkId: bookMarkId,
		Title:      req.Title,
		Url:        req.Url,
		CateId:     cateItem.CateId,
		CateName:   cateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_BOOK_MARK,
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

func (apiImpl *ProjectBookMarkApiImpl) addRemoveBookMarkEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	bookMarkItem *bookmark_dao.BookMarkInfoDbItem,
	cateItem *bookmark_dao.CateInfoDbItem,
	bookMarkId string, nowTime int64) {
	eventData, err := anypb.New(&events_bookmark.RemoveBookMarkEvent{
		BookMarkId: bookMarkId,
		Title:      bookMarkItem.Title,
		Url:        bookMarkItem.Url,
		CateId:     cateItem.CateId,
		CateName:   cateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_BOOK_MARK,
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

func (apiImpl *ProjectBookMarkApiImpl) addSetBookMarkCateEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	bookMarkItem *bookmark_dao.BookMarkInfoDbItem,
	oldCateItem, newCateItem *bookmark_dao.CateInfoDbItem,
	bookMarkId string, nowTime int64) {
	eventData, err := anypb.New(&events_bookmark.SetBookMarkCateEvent{
		BookMarkId:  bookMarkId,
		Title:       bookMarkItem.Title,
		Url:         bookMarkItem.Url,
		OldCateId:   oldCateItem.CateId,
		OldCateName: oldCateItem.CateName,
		NewCateId:   newCateItem.CateId,
		NewCateName: newCateItem.CateName,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_BOOK_MARK,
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
