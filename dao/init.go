package dao

import (
	"context"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/alarm_dao"
	"jihulab.com/linksaas/server/api-server/dao/api_coll_dao"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/bulletin_dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/dao/client_cfg_dao"
	"jihulab.com/linksaas/server/api-server/dao/code_dao"
	"jihulab.com/linksaas/server/api-server/dao/comment_dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/dao/docker_dao"
	"jihulab.com/linksaas/server/api-server/dao/event_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/idea_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/org_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/dao/pub_search_dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
	"jihulab.com/linksaas/server/api-server/dao/rss_dao"
	"jihulab.com/linksaas/server/api-server/dao/short_note_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_app_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
	"jihulab.com/linksaas/server/api-server/dao/watch_dao"
)

var _mongoClient *mongo.Client

var CacheDao *_CacheDao
var KeywordDao *_KeywordDao
var BgTaskDao *_BgTaskDao
var MsgDataDao *_MsgDataDao
var VersionDao *_VersionDao

func InitDao(mgoDb *mongo.Database, rdb *redis.Client) (err error) {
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

	err = client_cfg_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = short_note_dao.InitDao(mgoDb)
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

	err = cicd_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = project_entry_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = watch_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	err = comment_dao.InitDao(mgoDb)
	if err != nil {
		return
	}

	return
}

func StartSession() (mongo.Session, error) {
	return _mongoClient.StartSession()
}

func EndSession(sess mongo.Session) {
	sess.EndSession(context.Background())
}
