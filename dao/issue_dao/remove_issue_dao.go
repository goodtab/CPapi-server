package issue_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type _RemoveIssueDao struct {
	mc *mongo.Collection
}

func newRemoveIssueDao(db *mongo.Database) (*_RemoveIssueDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "info_remove")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RemoveIssueDao{mc: mc}, nil
}

func (db *_RemoveIssueDao) Insert(ctx context.Context, dbItem *IssueInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}
