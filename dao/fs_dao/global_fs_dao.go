package fs_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

const _GLOBAL_FS_APP_STORE = "appStore"
const _GLOBAL_FS_BOOK_STORE = "bookStore"
const _GLOBAL_FS_DOCKER_TEMPLATE = "dockerTemplate"
const _GLOBAL_FS_RSS = "rss"
const _GLOBAL_FS_PUB_SEARCH = "pubSearch"

type GlobalFsDbItem struct {
	Key  string `bson:"_id"`
	FsId string `bson:"fsId"`
}

type _GlobalFsDao struct {
	mc *mongo.Collection
}

func newGlobalFsDao(db *mongo.Database) (*_GlobalFsDao, error) {
	mc := db.Collection(db_ns.DB_NS_FS + "global_fs")
	return &_GlobalFsDao{mc: mc}, nil

}

func (db *_GlobalFsDao) InsertAppStoreFs(ctx context.Context, fsId string) error {
	_, err := db.mc.InsertOne(ctx, &GlobalFsDbItem{
		Key:  _GLOBAL_FS_APP_STORE,
		FsId: fsId,
	})
	return err
}

func (db *_GlobalFsDao) ExistAppStoreFs(ctx context.Context) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": _GLOBAL_FS_APP_STORE})
	return count > 0, err
}

func (db *_GlobalFsDao) GetAppStoreFs(ctx context.Context) (string, error) {
	dbItem := &GlobalFsDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": _GLOBAL_FS_APP_STORE}).Decode(dbItem)
	if err != nil {
		return "", err
	}
	return dbItem.FsId, nil
}

func (db *_GlobalFsDao) InsertBookStoreFs(ctx context.Context, fsId string) error {
	_, err := db.mc.InsertOne(ctx, &GlobalFsDbItem{
		Key:  _GLOBAL_FS_BOOK_STORE,
		FsId: fsId,
	})
	return err
}

func (db *_GlobalFsDao) ExistBookStoreFs(ctx context.Context) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": _GLOBAL_FS_BOOK_STORE})
	return count > 0, err
}

func (db *_GlobalFsDao) GetBookStoreFs(ctx context.Context) (string, error) {
	dbItem := &GlobalFsDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": _GLOBAL_FS_BOOK_STORE}).Decode(dbItem)
	if err != nil {
		return "", err
	}
	return dbItem.FsId, nil
}

func (db *_GlobalFsDao) InsertDockerTemplateFs(ctx context.Context, fsId string) error {
	_, err := db.mc.InsertOne(ctx, &GlobalFsDbItem{
		Key:  _GLOBAL_FS_DOCKER_TEMPLATE,
		FsId: fsId,
	})
	return err
}

func (db *_GlobalFsDao) ExistDockerTemplateFs(ctx context.Context) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": _GLOBAL_FS_DOCKER_TEMPLATE})
	return count > 0, err
}

func (db *_GlobalFsDao) GetDockerTemplateFs(ctx context.Context) (string, error) {
	dbItem := &GlobalFsDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": _GLOBAL_FS_DOCKER_TEMPLATE}).Decode(dbItem)
	if err != nil {
		return "", err
	}
	return dbItem.FsId, nil
}

func (db *_GlobalFsDao) InsertRssFs(ctx context.Context, fsId string) error {
	_, err := db.mc.InsertOne(ctx, &GlobalFsDbItem{
		Key:  _GLOBAL_FS_RSS,
		FsId: fsId,
	})
	return err
}

func (db *_GlobalFsDao) ExistRssFs(ctx context.Context) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": _GLOBAL_FS_RSS})
	return count > 0, err
}

func (db *_GlobalFsDao) GetRssFs(ctx context.Context) (string, error) {
	dbItem := &GlobalFsDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": _GLOBAL_FS_RSS}).Decode(dbItem)
	if err != nil {
		return "", err
	}
	return dbItem.FsId, nil
}

func (db *_GlobalFsDao) InsertPubSearchFs(ctx context.Context, fsId string) error {
	_, err := db.mc.InsertOne(ctx, &GlobalFsDbItem{
		Key:  _GLOBAL_FS_PUB_SEARCH,
		FsId: fsId,
	})
	return err
}

func (db *_GlobalFsDao) ExistPubSearchFs(ctx context.Context) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": _GLOBAL_FS_PUB_SEARCH})
	return count > 0, err
}

func (db *_GlobalFsDao) GetPubSearchFs(ctx context.Context) (string, error) {
	dbItem := &GlobalFsDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": _GLOBAL_FS_PUB_SEARCH}).Decode(dbItem)
	if err != nil {
		return "", err
	}
	return dbItem.FsId, nil
}
