package search_dao

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/elastic/go-elasticsearch/v7"
	"go.uber.org/zap"
)

type _DocUpsert struct {
	Doc         interface{} `json:"doc"`
	DocAsUpsert bool        `json:"doc_as_upsert"`
}

func setIndexDoc(docId, indexName string, esClient *elasticsearch.Client, logger *zap.Logger, dbItem interface{}) error {
	content, err := json.Marshal(&_DocUpsert{
		Doc:         dbItem,
		DocAsUpsert: true,
	})
	if err != nil {
		return err
	}
	fmt.Println("update index", docId, indexName, content)
	res, err := esClient.Update(indexName, docId, bytes.NewReader(content))
	if err != nil {
		return err
	}
	respStr := res.String()
	if res.IsError() {
		if logger != nil {
			logger.Error("update doc failed", zap.String("index", indexName), zap.String("content", string(content)), zap.String("response", respStr))
		}
		return errors.New(respStr)
	}
	return nil
}

func removeIndexDoc(docId, indexName string, esClient *elasticsearch.Client, logger *zap.Logger) error {
	res, err := esClient.Delete(indexName, docId)
	if err != nil {
		return err
	}
	respStr := res.String()
	if res.IsError() {
		if logger != nil {
			logger.Error("remove doc failed", zap.String("docId", docId), zap.String("index", indexName), zap.String("response", respStr))
		}
		return errors.New("remove index failed")
	}
	return nil
}
