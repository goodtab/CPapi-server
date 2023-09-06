package dao

import (
	"context"
	"fmt"
	"os"

	"github.com/elastic/go-elasticsearch/v7"
	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"jihulab.com/linksaas/server/api-server/dao/alarm_dao"
	"jihulab.com/linksaas/server/api-server/dao/api_coll_dao"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/award_dao"
	"jihulab.com/linksaas/server/api-server/dao/bookstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/bulletin_dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/client_cfg_dao"
	"jihulab.com/linksaas/server/api-server/dao/code_dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/dao/docker_dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/dao/event_dao"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/idea_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/org_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_app_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/pub_search_dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/dao/rss_dao"
	"jihulab.com/linksaas/server/api-server/dao/script_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
	"jihulab.com/linksaas/server/api-server/dao/short_note_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_app_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
)

var _mongoClient *mongo.Client

var CacheDao *_CacheDao
var KeywordDao *_KeywordDao
var BgTaskDao *_BgTaskDao
var MsgDataDao *_MsgDataDao
var VersionDao *_VersionDao

func InitDao(mgoDb *mongo.Database, rdb *redis.Client, esClient *elasticsearch.Client, searchLogger *zap.Logger) (err error) {
	_mongoClient = mgoDb.Client()
	CacheDao, err = newCacheDao(rdb)
	if err != nil {
		return
	}
	KeywordDao, err = newKeywordDao(mgoDb)
	if err != nil {
		return
	}
	BgTaskDao, err = newBgTaskDao(mgoDb)
	if err != nil {
		return
	}
	MsgDataDao, err = newMsgDataDao(mgoDb)
	if err != nil {
		return
	}
	VersionDao, err = newVersionDao(mgoDb)
	if err != nil {
		return
	}

	err = issue_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = project_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = appraise_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = event_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = channel_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = user_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = fs_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = user_kb_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = project_doc_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = expert_qa_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = client_cfg_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = project_app_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = project_book_shelf_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = award_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = short_note_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = robot_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = earthly_dao.InitDao(mgoDb)
	if err != nil {
		return
	}
	err = script_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = test_case_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = org_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = requirement_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = appstore_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = bookstore_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = user_app_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = code_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = idea_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = alarm_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = user_book_shelf_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = bulletin_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = data_anno_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = docker_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = api_coll_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = rss_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = pub_search_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = search_dao.InitDao(esClient, searchLogger)
	if err != nil {
		return
	}

	go func() {
		upErr := upgradeDb()
		if upErr != nil {
			fmt.Println(upErr)
			os.Exit(1)
		}
	}()
	return
}

func StartSession() (mongo.Session, error) {
	return _mongoClient.StartSession()
}

func EndSession(sess mongo.Session) {
	sess.EndSession(context.Background())
}
