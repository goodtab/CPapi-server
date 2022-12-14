package issue_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type SpritLinkDocDbItem struct {
	SpritLinkDocId string `bson:"_id"`
	ProjectId      string `bson:"projectId"`
	SpritId        string `bson:"spritId"`
	DocId          string `bson:"docId"`
	LinkUserId     string `bson:"linkUserId"`
	LinkTime       int64  `bson:"linkTime"`
}

func (item *SpritLinkDocDbItem) ToLinkDocInfo(title string) *project_sprit_api.LinkDocInfo {
	return &project_sprit_api.LinkDocInfo{
		DocId:      item.DocId,
		ProjectId:  item.ProjectId,
		Title:      title,
		LinkUserId: item.LinkUserId,
		LinkTime:   item.LinkTime,
	}
}

type _SpritLinkDocDao struct {
	mc *mongo.Collection
}

func newSpritLinkDocDao(db *mongo.Database) (*_SpritLinkDocDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "sprit_link_doc")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"spritId", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"docId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_SpritLinkDocDao{mc: mc}, nil
}

func (db *_SpritLinkDocDao) Insert(ctx context.Context, dbItem *SpritLinkDocDbItem) error {
	dbItem.SpritLinkDocId = db.genSpritLinkDocId(dbItem.SpritId, dbItem.DocId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_SpritLinkDocDao) genSpritLinkDocId(spritId, docId string) string {
	return fmt.Sprintf("%s:%s", spritId, docId)
}

func (db *_SpritLinkDocDao) ListBySprit(ctx context.Context, projectId, spritId string) ([]*SpritLinkDocDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "spritId": spritId},
		options.Find().SetSort(bson.M{"linkTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*SpritLinkDocDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SpritLinkDocDao) Exist(ctx context.Context, projectId, spritId, docId string) (bool, error) {
	spritLinkDocId := db.genSpritLinkDocId(spritId, docId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": spritLinkDocId})
	return count > 0, err
}

func (db *_SpritLinkDocDao) Get(ctx context.Context, projectId, spritId, docId string) (*SpritLinkDocDbItem, error) {
	spritLinkDocId := db.genSpritLinkDocId(spritId, docId)
	retItem := &SpritLinkDocDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": spritLinkDocId}).Decode(retItem)
	return retItem, err
}

func (db *_SpritLinkDocDao) Remove(ctx context.Context, projectId, spritId, docId string) error {
	spritLinkDocId := db.genSpritLinkDocId(spritId, docId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"projectId": projectId, "_id": spritLinkDocId})
	return err
}

func (db *_SpritLinkDocDao) RemoveBySprit(ctx context.Context, projectId, spritId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "spritId": spritId})
	return err
}

func (db *_SpritLinkDocDao) RemoveByDoc(ctx context.Context, projectId, docId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "docId": docId})
	return err
}
