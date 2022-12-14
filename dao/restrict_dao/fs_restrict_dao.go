package restrict_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/admin-proto-gen-go/fs_admin"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type FsRestrictDbItem struct {
	FsId              string `bson:"_id"`
	HasTtl            bool   `bson:"hasTtl"`
	Ttl               uint32 `bson:"ttl"`
	MaxFileSize       uint32 `bson:"maxFileSize"`
	TotalSize         uint64 `bson:"totalSize"`
	AutoRemoveOldFile bool   `bson:"autoRemoveOldFile"`
}

func (item *FsRestrictDbItem) ToFsRestrict() *fs_admin.FsRestrict {
	return &fs_admin.FsRestrict{
		FsId:              item.FsId,
		HasTtl:            item.HasTtl,
		Ttl:               item.Ttl,
		MaxFileSize:       item.MaxFileSize,
		TotalSize:         item.TotalSize,
		AutoRemoveOldFile: item.AutoRemoveOldFile,
	}
}

type _FsRestrictDao struct {
	mc *mongo.Collection
}

func newFsRestrictDao(db *mongo.Database) (*_FsRestrictDao, error) {
	mc := db.Collection(db_ns.DB_NS_RESTRICT + "fs")
	return &_FsRestrictDao{mc: mc}, nil
}

func (db *_FsRestrictDao) Set(ctx context.Context, dbItem *FsRestrictDbItem) error {
	_, err := db.mc.UpdateByID(ctx, dbItem.FsId, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_FsRestrictDao) Exist(ctx context.Context, fsId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": fsId})
	return count > 0, err
}

func (db *_FsRestrictDao) Get(ctx context.Context, fsId string) (*FsRestrictDbItem, error) {
	retItem := &FsRestrictDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": fsId}).Decode(retItem)
	return retItem, err
}

func (db *_FsRestrictDao) Remove(ctx context.Context, fsId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": fsId})
	return err
}

func (db *_FsRestrictDao) ListById(ctx context.Context, fsIdList []string) ([]*FsRestrictDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": fsIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*FsRestrictDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
