package project_doc_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_doc"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
)

func (apiImpl *ProjectDocApiImpl) addCreateSpaceEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.CreateDocSpaceRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceId string, nowTime int64) {
	eventData, err := anypb.New(&events_doc.CreateSpaceEvent{
		DocSpaceId: docSpaceId,
		Title:      req.BaseInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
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

func (apiImpl *ProjectDocApiImpl) addUpdateSpaceEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.UpdateDocSpaceRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem) {
	eventData, err := anypb.New(&events_doc.UpdateSpaceEvent{
		DocSpaceId: req.DocSpaceId,
		OldTitle:   docSpaceItem.BaseInfo.Title,
		NewTitle:   req.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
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

func (apiImpl *ProjectDocApiImpl) addRemoveSpaceEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem) {
	eventData, err := anypb.New(&events_doc.RemoveSpaceEvent{
		DocSpaceId: docSpaceItem.DocSpaceId,
		Title:      docSpaceItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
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

func (apiImpl *ProjectDocApiImpl) addCreateDocEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.CreateDocRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docId string, nowTime int64,
) {
	eventData, err := anypb.New(&events_doc.CreateDocEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        docId,
		Title:        req.BaseInfo.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           docId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addUpdateDocEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.UpdateDocContentRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.UpdateDocEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        req.DocId,
		OldTitle:     docItem.BaseInfo.Title,
		NewTitle:     req.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           req.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addUpdateTagEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
	oldTagList, newTagList []*events_doc.TagInfo,
) {
	eventData, err := anypb.New(&events_doc.UpdateTagEvent{
		DocSpaceId:   docSpaceItem.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        docItem.DocId,
		Title:        docItem.BaseInfo.Title,
		OldTagList:   oldTagList,
		NewTagList:   newTagList,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           docItem.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addMoveDocToRecycleEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.RemoveDocRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.MoveDocToRecycleEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        req.DocId,
		Title:        docItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           req.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addMoveDocEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	srcDocSpaceItem, destDocSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.MoveDocEvent{
		SrcDocSpaceId:    srcDocSpaceItem.DocSpaceId,
		SrcDocSpaceName:  srcDocSpaceItem.BaseInfo.Title,
		DestDocSpaceId:   destDocSpaceItem.DocSpaceId,
		DestDocSpaceName: destDocSpaceItem.BaseInfo.Title,
		DocId:            docItem.DocId,
		Title:            docItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           docItem.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addRemoveDocEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.RemoveDocInRecycleRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.RemoveDocEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        req.DocId,
		Title:        docItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           req.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addRecoverDocEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.RecoverDocInRecycleRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.RecoverDocEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        req.DocId,
		Title:        docItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           req.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addWatchDocEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.WatchDocRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.WatchDocEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        req.DocId,
		Title:        docItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           req.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectDocApiImpl) addUnWatchDocEvent(
	sessionItem *dao.SessionDbItem,
	req *project_doc_api.UnWatchDocRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	docSpaceItem *project_doc_dao.DocSpaceDbItem,
	docItem *project_doc_dao.DocDbItem,
) {
	eventData, err := anypb.New(&events_doc.UnWatchDocEvent{
		DocSpaceId:   req.DocSpaceId,
		DocSpaceName: docSpaceItem.BaseInfo.Title,
		DocId:        req.DocId,
		Title:        docItem.BaseInfo.Title,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	nowTime := time.Now().UnixNano() / 1e6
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_DOC,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_DOC,
			RefId:           req.DocId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
