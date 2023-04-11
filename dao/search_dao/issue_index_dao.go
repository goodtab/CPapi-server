package search_dao

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/elastic/go-elasticsearch/v7"
	"go.uber.org/zap"
	"jihulab.com/linksaas/proto-gen-go/search_api"
	"jihulab.com/linksaas/server/api-server/utils"
)

const _PROJECT_ISSUE_INDEX = "project_issue"

type IssueIndexDbItem struct {
	ProjectId string `json:"projectId"`
	TimeStamp int64  `json:"timeStamp"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	IssueType int8   `json:"issueType"`
}

type _IssueIndexDao struct {
	esClient     *elasticsearch.Client
	logger       *zap.Logger
	enableSearch bool
}

type _SearchIssueItemSource struct {
	ProjectId string `json:"projectId"`
}

type _SearchIssueItemHighlight struct {
	Title   []string `json:"title"`
	Content []string `json:"content"`
}

type _SearchIssueItem struct {
	DocId     string                    `json:"_id"`
	Source    _SearchIssueItemSource    `json:"_source"`
	Highlight _SearchIssueItemHighlight `json:"highlight"`
}

type _SearchIssueHitsTotal struct {
	Value int `json:"value"`
}

type _SearchIssueHits struct {
	Total _SearchIssueHitsTotal `json:"total"`
	Hits  []_SearchIssueItem    `json:"hits"`
}

type _SearchIssueResponse struct {
	Hits _SearchIssueHits `json:"hits"`
}

func newIssueIndexDao(esClient *elasticsearch.Client, logger *zap.Logger) (*_IssueIndexDao, error) {
	if esClient == nil {
		return &_IssueIndexDao{}, nil
	}
	//检查index是否存在
	existRes, err := esClient.Indices.Exists([]string{_PROJECT_ISSUE_INDEX})
	if err != nil {
		return nil, err
	}
	defer existRes.Body.Close()
	if existRes.StatusCode == 200 {
		return &_IssueIndexDao{esClient: esClient, logger: logger, enableSearch: true}, nil
	}
	//创建index
	createIndex := esClient.Indices.Create
	createRes, err := createIndex(_PROJECT_ISSUE_INDEX, createIndex.WithBody(strings.NewReader(`{
		"mappings":{
			"properties": {
				"projectId": {"type": "keyword"},
				"timeStamp": {"type": "long"},
				"title": {"type": "text", "analyzer": "ik_max_word"},
				"content": {"type": "text", "analyzer": "ik_max_word"},
				"issueType": {"type": "byte"}
			}
		}
	}`)))
	if err != nil {
		return nil, err
	}
	defer createRes.Body.Close()
	if createRes.StatusCode != 200 {
		return nil, errors.New("create index failed")
	}
	return &_IssueIndexDao{esClient: esClient, logger: logger, enableSearch: true}, nil
}

func (db *_IssueIndexDao) Update(issueId string, dbItem *IssueIndexDbItem) error {
	if !db.enableSearch {
		return nil
	}
	dbItem.Content = utils.ConvertPromiseMsg(dbItem.Content)
	return setIndexDoc(issueId, _PROJECT_ISSUE_INDEX, db.esClient, db.logger, dbItem)
}

func (db *_IssueIndexDao) Remove(issueId string) error {
	if !db.enableSearch {
		return nil
	}
	return removeIndexDoc(issueId, _PROJECT_ISSUE_INDEX, db.esClient, db.logger)
}

func (db *_IssueIndexDao) Search(
	projectIdList []string,
	keyWord string,
	issueType int8,
	timeFilter *TimeRangeFilter,
	offset, limit int) (uint32, []*search_api.IssueResultItem, error) {
	emptyList := []*search_api.IssueResultItem{}

	if !db.enableSearch {
		return 0, emptyList, nil
	}

	if len(projectIdList) == 0 || len(keyWord) == 0 || limit == 0 {
		return 0, emptyList, nil
	}
	filterList := []map[string]interface{}{
		{
			"terms": map[string]interface{}{
				"projectId": projectIdList,
			},
		},
		{
			"term": map[string]interface{}{
				"issueType": issueType,
			},
		},
	}
	if timeFilter != nil && timeFilter.Filter {
		filterList = append(filterList, map[string]interface{}{
			"range": map[string]interface{}{
				"timeStamp": map[string]interface{}{
					"gte": timeFilter.FromTimeStamp,
					"lte": timeFilter.ToTimeStamp,
				},
			},
		})
	}

	mustList := []map[string]interface{}{
		{
			"multi_match": map[string]interface{}{
				"query":                keyWord,
				"operator":             "or",
				"fields":               []string{"title", "content"},
				"minimum_should_match": "75%",
			},
		},
	}
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   mustList,
				"filter": filterList,
			},
		},
		"highlight": map[string]interface{}{
			"boundary_scanner_locale": "zh_CN",
			"fields": map[string]interface{}{
				"title":   map[string]interface{}{},
				"content": map[string]interface{}{},
			},
		},
	}
	queryData, err := json.Marshal(query)
	if err != nil {
		return 0, emptyList, err
	}

	search := db.esClient.Search
	res, err := search(search.WithIndex(_PROJECT_ISSUE_INDEX), search.WithFrom(offset), search.WithSize(limit),
		search.WithSort("timeStamp:-1"), search.WithSource("_id", "projectId"), search.WithBody(bytes.NewReader(queryData)))
	if err != nil {
		return 0, emptyList, err
	}
	defer res.Body.Close()

	respData, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return 0, emptyList, err
	}
	if res.IsError() {
		return 0, emptyList, errors.New(string(respData))
	}

	result := &_SearchIssueResponse{}
	err = json.Unmarshal(respData, result)
	if err != nil {
		return 0, emptyList, err
	}
	itemList := []*search_api.IssueResultItem{}
	for _, hit := range result.Hits.Hits {
		title := "<div/>"
		if hit.Highlight.Title != nil {
			title = fmt.Sprintf("<div>%s</div>", strings.Join(hit.Highlight.Title, ""))
		}
		content := "<div/>"
		if hit.Highlight.Content != nil {
			content = fmt.Sprintf("<div>%s</div>", strings.Join(hit.Highlight.Content, ""))
		}
		itemList = append(itemList, &search_api.IssueResultItem{
			ProjectId: hit.Source.ProjectId,
			IssueId:   hit.DocId,
			Title:     title,
			Content:   content,
		})
	}
	return uint32(result.Hits.Total.Value), itemList, nil
}
