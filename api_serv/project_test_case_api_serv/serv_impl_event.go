package project_test_case_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_test_case"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
)

func (apiImpl *ProjectTestCaseApiImpl) addCreateEntryEvent(
	sessionItem *dao.SessionDbItem,
	req *project_test_case_api.CreateEntryRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	parentEntryItem *test_case_dao.EntryDbItem,
	entryId string, nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.CreateEntryEvent{
		EntryId:       entryId,
		EntryType:     uint32(req.EntryType),
		Title:         req.Title,
		ParentEntryId: parentEntryItem.EntryId,
		ParentTitle:   parentEntryItem.Title,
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

	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	refId := projectItem.ProjectId
	if req.EntryType == project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC {
		refType = events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE
		refId = entryId
	}

	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         refType,
			RefId:           refId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addMoveEntryEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem, parentEntryItem *test_case_dao.EntryDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.MoveEntryEvent{
		EntryId:       entryItem.EntryId,
		EntryType:     entryItem.EntryType,
		Title:         entryItem.Title,
		ParentEntryId: parentEntryItem.EntryId,
		ParentTitle:   parentEntryItem.Title,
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

	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	refId := projectItem.ProjectId
	if entryItem.EntryType == uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		refType = events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE
		refId = entryItem.EntryId
	}

	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         refType,
			RefId:           refId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addUpdateEntryTitleEvent(
	sessionItem *dao.SessionDbItem,
	req *project_test_case_api.UpdateEntryTitleRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.UpdateEntryTitleEvent{
		EntryId:   entryItem.EntryId,
		EntryType: entryItem.EntryType,
		OldTitle:  entryItem.Title,
		NewTitle:  req.Title,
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

	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	refId := projectItem.ProjectId
	if entryItem.EntryType == uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		refType = events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE
		refId = entryItem.EntryId
	}

	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         refType,
			RefId:           refId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addRemoveEntryEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
) {
	eventData, err := anypb.New(&events_test_case.RemoveEntryEvent{
		EntryId:   entryItem.EntryId,
		EntryType: entryItem.EntryType,
		Title:     entryItem.Title,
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

	refType := events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT
	refId := projectItem.ProjectId
	if entryItem.EntryType == uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		refType = events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE
		refId = entryItem.EntryId
	}

	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       time.Now().UnixNano() / 1e6,
			RefType:         refType,
			RefId:           refId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addAddRuleEvent(
	sessionItem *dao.SessionDbItem,
	req *project_test_case_api.AddRuleRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	ruleId string, nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.AddRuleEvent{
		RuleId: ruleId,
		RuleInfo: &events_test_case.RuleInfo{
			Desc:         req.BasicRule.Desc,
			PreCondition: req.BasicRule.PreCondition,
			ExpectResult: req.BasicRule.ExpectResult,
		},
		EntryId:    entryItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectTestCaseApiImpl) addUpdateRuleEvent(
	sessionItem *dao.SessionDbItem,
	req *project_test_case_api.UpdateRuleRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	ruleItem *test_case_dao.RuleDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.UpdateRuleEvent{
		RuleId: req.RuleId,
		OldRuleInfo: &events_test_case.RuleInfo{
			Desc:         ruleItem.BasicRule.Desc,
			PreCondition: ruleItem.BasicRule.PreCondition,
			ExpectResult: ruleItem.BasicRule.ExpectResult,
		},
		NewRuleInfo: &events_test_case.RuleInfo{
			Desc:         req.BasicRule.Desc,
			PreCondition: req.BasicRule.PreCondition,
			ExpectResult: req.BasicRule.ExpectResult,
		},
		EntryId:    entryItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addRemoveRuleEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	ruleItem *test_case_dao.RuleDbItem,
) {
	eventData, err := anypb.New(&events_test_case.RemoveRuleEvent{
		RuleId: ruleItem.RuleId,
		RuleInfo: &events_test_case.RuleInfo{
			Desc:         ruleItem.BasicRule.Desc,
			PreCondition: ruleItem.BasicRule.PreCondition,
			ExpectResult: ruleItem.BasicRule.ExpectResult,
		},
		EntryId:    ruleItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       time.Now().UnixNano() / 1e6,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addAddMetricEvent(
	sessionItem *dao.SessionDbItem,
	req *project_test_case_api.AddMetricRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	metricId string, nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.AddMetricEvent{
		MetricId: metricId,
		MetricInfo: &events_test_case.MetricInfo{
			Desc:  req.BasicMetric.Desc,
			Value: req.BasicMetric.Value,
		},
		EntryId:    entryItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})

}

func (apiImpl *ProjectTestCaseApiImpl) addUpdateMetricEvent(
	sessionItem *dao.SessionDbItem,
	req *project_test_case_api.UpdateMetricRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	metricItem *test_case_dao.MetricDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_test_case.UpdateMetricEvent{
		MetricId: req.MetricId,
		OldMetricInfo: &events_test_case.MetricInfo{
			Desc:  metricItem.BasicMetric.Desc,
			Value: metricItem.BasicMetric.Value,
		},
		NewMetricInfo: &events_test_case.MetricInfo{
			Desc:  req.BasicMetric.Desc,
			Value: req.BasicMetric.Value,
		},
		EntryId:    entryItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addRemoveMetricEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
	metricItem *test_case_dao.MetricDbItem,
) {
	eventData, err := anypb.New(&events_test_case.RemoveMetricEvent{
		MetricId: metricItem.MetricId,
		MetricInfo: &events_test_case.MetricInfo{
			Desc:  metricItem.BasicMetric.Desc,
			Value: metricItem.BasicMetric.Value,
		},
		EntryId:    entryItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       time.Now().UnixNano() / 1e6,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *ProjectTestCaseApiImpl) addUpdateContentEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	entryItem *test_case_dao.EntryDbItem,
) {
	eventData, err := anypb.New(&events_test_case.UpdateContentEvent{
		EntryId:    entryItem.EntryId,
		EntryTitle: entryItem.Title,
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
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_TEST_CASE,
			EventTime:       time.Now().UnixNano() / 1e6,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_TEST_CASE,
			RefId:           entryItem.EntryId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
