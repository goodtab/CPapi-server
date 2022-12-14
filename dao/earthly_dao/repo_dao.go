package earthly_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicRepoInfoDbItem struct {
	RepoUrl string `bson:"repoUrl"`
}

type RepoInfoDbItem struct {
	RepoId       string              `bson:"_id"`
	ProjectId    string              `bson:"projectId"`
	BasicInfo    BasicRepoInfoDbItem `bson:"basicInfo"`
	CreateUserId string              `bson:"createUserId"`
	CreateTime   int64               `bson:"createTime"`
	ActionCount  uint32              `bson:"actionCount"`
}

func (item *RepoInfoDbItem) ToRepoInfo(robotList []*robot_earthly_api.RobotInfo) *robot_earthly_api.RepoInfo {
	return &robot_earthly_api.RepoInfo{
		RepoId:    item.RepoId,
		ProjectId: item.ProjectId,
		BasicInfo: &robot_earthly_api.BasicRepoInfo{
			RepoUrl: item.BasicInfo.RepoUrl,
		},
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		RobotList:    robotList,
		ActionCount:  item.ActionCount,
	}
}

type _RepoInfoDao struct {
	mc *mongo.Collection
}

func newRepoInfoDao(db *mongo.Database) (*_RepoInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_EARTHLY + "repo")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RepoInfoDao{mc: mc}, nil
}

func (db *_RepoInfoDao) Insert(ctx context.Context, dbItem *RepoInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RepoInfoDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_RepoInfoDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*RepoInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RepoInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RepoInfoDao) Exist(ctx context.Context, projectId, repoId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": repoId})
	return count > 0, err
}

func (db *_RepoInfoDao) Get(ctx context.Context, projectId, repoId string) (*RepoInfoDbItem, error) {
	retItem := &RepoInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": repoId}).Decode(retItem)
	return retItem, err
}

func (db *_RepoInfoDao) Remove(ctx context.Context, projectId, repoId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"projectId": projectId, "_id": repoId})
	return err
}

func (db *_RepoInfoDao) IncActionCount(ctx context.Context, projectId, repoId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": repoId}, bson.M{"$inc": bson.M{"actionCount": 1}})
	return err
}

func (db *_RepoInfoDao) DecActionCount(ctx context.Context, projectId, repoId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": repoId}, bson.M{"$inc": bson.M{"actionCount": -1}})
	return err
}
