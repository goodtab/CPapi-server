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
)

const _PROJECT_BOOKMARK_INDEX = "project_bookmark"

type BookMarkIndexDbItem struct {
	ProjectId string `json:"projectId"`
	TimeStamp int64  `json:"timeStamp"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CateId    string `json:"cateId"`
}

type _BookMarkIndexDao struct {
	esClient     *elasticsearch.Client
	logger       *zap.Logger
	enableSearch bool
}

type _SearchBookMarkItemSource struct {
	ProjectId string `json:"projectId"`
	CateId    string `json:"cateId"`
}

type _SearchBookMarkItemHighlight struct {
	Title   []string `json:"title"`
	Content []string `json:"content"`
}

type _SearchBookMarkItem struct {
	BookMarkId string                       `json:"_id"`
	Source     _SearchBookMarkItemSource    `json:"_source"`
	Highlight  _SearchBookMarkItemHighlight `json:"highlight"`
}

type _SearchBookMarkHitsTotal struct {
	Value int `json:"value"`
}

type _SearchBookMarkHits struct {
	Total _SearchBookMarkHitsTotal `json:"total"`
	Hits  []_SearchBookMarkItem    `json:"hits"`
}

type _SearchBookMarkResponse struct {
	Hits _SearchBookMarkHits `json:"hits"`
}

func newBookMarkIndexDao(esClient *elasticsearch.Client, logger *zap.Logger) (*_BookMarkIndexDao, error) {
	if esClient == nil {
		return &_BookMarkIndexDao{}, nil
	}
	//检查index是否存在
	existRes, err := esClient.Indices.Exists([]string{_PROJECT_BOOKMARK_INDEX})
	if err != nil {
		return nil, err
	}
	defer existRes.Body.Close()
	if existRes.StatusCode == 200 {
		return &_BookMarkIndexDao{esClient: esClient, logger: logger, enableSearch: true}, nil
	}
	//创建index
	createIndex := esClient.Indices.Create
	createRes, err := createIndex(_PROJECT_BOOKMARK_INDEX, createIndex.WithBody(strings.NewReader(`{
		"mappings":{
			"properties": {
				"projectId": {"type": "keyword"},
				"timeStamp": {"type": "long"},
				"title": {"type": "text", "analyzer": "ik_max_word"},
				"content": {"type": "text", "analyzer": "ik_max_word"},
				"cateId": {"type": "keyword"}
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
	return &_BookMarkIndexDao{esClient: esClient, logger: logger, enableSearch: true}, nil
}

func (db *_BookMarkIndexDao) Update(bookMarkId string, dbItem *BookMarkIndexDbItem) error {
	if !db.enableSearch {
		return nil
	}
	return setIndexDoc(bookMarkId, _PROJECT_BOOKMARK_INDEX, db.esClient, db.logger, dbItem)
}

func (db *_BookMarkIndexDao) Remove(bookMarkId string) error {
	if !db.enableSearch {
		return nil
	}
	return removeIndexDoc(bookMarkId, _PROJECT_BOOKMARK_INDEX, db.esClient, db.logger)
}

func (db *_BookMarkIndexDao) Search(
	projectIdList []string,
	keyWord string,
	filterByCateId bool, cateId string,
	timeFilter *TimeRangeFilter,
	offset, limit int) (uint32, []*search_api.BookMarkResultItem, error) {
	emptyList := []*search_api.BookMarkResultItem{}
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

	if filterByCateId {
		filterList = append(filterList, map[string]interface{}{
			"term": map[string]interface{}{
				"cateId": cateId,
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
	res, err := search(search.WithIndex(_PROJECT_BOOKMARK_INDEX), search.WithFrom(offset), search.WithSize(limit),
		search.WithSource("_id", "projectId", "cateId"), search.WithBody(bytes.NewReader(queryData)))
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

	result := &_SearchBookMarkResponse{}
	err = json.Unmarshal(respData, result)
	if err != nil {
		return 0, emptyList, err
	}

	itemList := []*search_api.BookMarkResultItem{}
	for _, hit := range result.Hits.Hits {
		title := "<div/>"
		if hit.Highlight.Title != nil {
			title = fmt.Sprintf("<div>%s</div>", strings.Join(hit.Highlight.Title, ""))
		}
		content := "<div/>"
		if hit.Highlight.Content != nil {
			content = fmt.Sprintf("<div>%s</div>", strings.Join(hit.Highlight.Content, ""))
		}
		itemList = append(itemList, &search_api.BookMarkResultItem{
			ProjectId:  hit.Source.ProjectId,
			CateId:     hit.Source.CateId,
			BookMarkId: hit.BookMarkId,
			Title:      title,
			Content:    content,
		})
	}
	return uint32(result.Hits.Total.Value), itemList, nil
}
