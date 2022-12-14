package search_dao

import (
	"github.com/elastic/go-elasticsearch/v7"
	"go.uber.org/zap"
)

var ChannelMsgIndexDao *_ChannelMsgIndexDao
var DocIndexDao *_DocIndexDao
var IssueIndexDao *_IssueIndexDao

func InitDao(esClient *elasticsearch.Client, logger *zap.Logger) (err error) {
	ChannelMsgIndexDao, err = newChannelMsgIndexDao(esClient, logger)
	if err != nil {
		return
	}
	DocIndexDao, err = newDocIndexDao(esClient, logger)
	if err != nil {
		return
	}
	IssueIndexDao, err = newIssueIndexDao(esClient, logger)
	if err != nil {
		return
	}
	return
}
