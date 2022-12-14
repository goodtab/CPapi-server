package project_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ProjectInviteDbItem struct {
	InviteCode   string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	CreateUserId string `bson:"createUserId"`
	ExpireTime   int64  `bson:"expireTime"`
}

type _ProjectInviteDao struct {
	mc *mongo.Collection
}

func newProjectInviteDao(db *mongo.Database) (*_ProjectInviteDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "invite")
	return &_ProjectInviteDao{mc: mc}, nil
}

func (db *_ProjectInviteDao) Insert(ctx context.Context, dbItem *ProjectInviteDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ProjectInviteDao) Get(ctx context.Context, inviteCode string) (*ProjectInviteDbItem, error) {
	retItem := &ProjectInviteDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": inviteCode}).Decode(retItem)
	return retItem, err
}
