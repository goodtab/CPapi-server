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

const _PROJECT_CHANNEL_MSG_INDEX = "project_channel_msg"

type ChannelMsgIndexDbItem struct {
	ProjectId string `json:"projectId"`
	TimeStamp int64  `json:"timeStamp"`
	Content   string `json:"content"`
	ChannelId string `json:"channelId"`
}

type _ChannelMsgIndexDao struct {
	esClient     *elasticsearch.Client
	logger       *zap.Logger
	enableSearch bool
}

type _SearchChannelMsgItemSource struct {
	ProjectId string `json:"projectId"`
	ChannelId string `json:"channelId"`
}

type _SearchChannelMsgItemHighlight struct {
	Content []string `json:"content"`
}

type _SearchChannelMsgItem struct {
	MsgId     string                         `json:"_id"`
	Source    _SearchChannelMsgItemSource    `json:"_source"`
	Highlight _SearchChannelMsgItemHighlight `json:"highlight"`
}

type _SearchChannelMsgHitsTotal struct {
	Value int `json:"value"`
}

type _SearchChannelMsgHits struct {
	Total _SearchChannelMsgHitsTotal `json:"total"`
	Hits  []_SearchChannelMsgItem    `json:"hits"`
}

type _SearchChannelMsgResponse struct {
	Hits _SearchChannelMsgHits `json:"hits"`
}

func newChannelMsgIndexDao(esClient *elasticsearch.Client, logger *zap.Logger) (*_ChannelMsgIndexDao, error) {
	if esClient == nil {
		return &_ChannelMsgIndexDao{}, nil
	}
	//检查index是否存在
	existRes, err := esClient.Indices.Exists([]string{_PROJECT_CHANNEL_MSG_INDEX})
	if err != nil {
		return nil, err
	}
	defer existRes.Body.Close()
	if existRes.StatusCode == 200 {
		return &_ChannelMsgIndexDao{esClient: esClient, logger: logger, enableSearch: true}, nil
	}
	//创建index
	createIndex := esClient.Indices.Create
	createRes, err := createIndex(_PROJECT_CHANNEL_MSG_INDEX, createIndex.WithBody(strings.NewReader(`{
		"mappings":{
			"properties": {
				"projectId": {"type": "keyword"},
				"timeStamp": {"type": "long"},
				"content": {"type": "text", "analyzer": "ik_max_word"},
				"channelId": {"type": "keyword"}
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
	return &_ChannelMsgIndexDao{esClient: esClient, logger: logger, enableSearch: true}, nil
}

func (db *_ChannelMsgIndexDao) Update(msgId string, dbItem *ChannelMsgIndexDbItem) error {
	if !db.enableSearch {
		return nil
	}
	dbItem.Content = utils.ConvertPromiseMsg(dbItem.Content)
	return setIndexDoc(msgId, _PROJECT_CHANNEL_MSG_INDEX, db.esClient, db.logger, dbItem)
}

func (db *_ChannelMsgIndexDao) Remove(msgId string) error {
	if !db.enableSearch {
		return nil
	}
	return removeIndexDoc(msgId, _PROJECT_CHANNEL_MSG_INDEX, db.esClient, db.logger)
}

func (db *_ChannelMsgIndexDao) Search(
	channelIdList []string,
	keyWord string,
	timeFilter *TimeRangeFilter,
	offset, limit int) (uint32, []*search_api.ChannelResultItem, error) {
	emptyList := []*search_api.ChannelResultItem{}
	if !db.enableSearch {
		return 0, emptyList, nil
	}
	if len(channelIdList) == 0 || len(keyWord) == 0 || limit == 0 {
		return 0, emptyList, nil
	}

	filterList := []map[string]interface{}{
		{
			"terms": map[string]interface{}{
				"channelId": channelIdList,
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
			"match": map[string]interface{}{
				"content": map[string]interface{}{
					"query":                keyWord,
					"minimum_should_match": "75%",
				},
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
				"content": map[string]interface{}{},
			},
		},
	}

	queryData, err := json.Marshal(query)
	if err != nil {
		return 0, emptyList, err
	}
	search := db.esClient.Search
	res, err := search(search.WithIndex(_PROJECT_CHANNEL_MSG_INDEX), search.WithFrom(offset), search.WithSize(limit),
		search.WithSort("timeStamp:-1"), search.WithSource("_id", "projectId", "channelId"), search.WithBody(bytes.NewReader(queryData)))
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

	result := &_SearchChannelMsgResponse{}
	err = json.Unmarshal(respData, result)
	if err != nil {
		return 0, emptyList, err
	}

	itemList := []*search_api.ChannelResultItem{}
	for _, hit := range result.Hits.Hits {
		content := "<div/>"
		if hit.Highlight.Content != nil {
			content = fmt.Sprintf("<div>%s</div>", strings.Join(hit.Highlight.Content, ""))
		}
		itemList = append(itemList, &search_api.ChannelResultItem{
			ProjectId: hit.Source.ProjectId,
			ChannelId: hit.Source.ChannelId,
			MsgId:     hit.MsgId,
			Content:   content,
		})
	}
	return uint32(result.Hits.Total.Value), itemList, nil
}
