package earthly_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type RobotLinkDbItem struct {
	LinkId    string `bson:"_id"` //自动生成
	ProjectId string `bson:"projectId"`
	RepoId    string `bson:"repoId"`
	RobotId   string `bson:"robotId"`
}

type _RobotLinkDao struct {
	mc *mongo.Collection
}

func newRobotLinkDao(db *mongo.Database) (*_RobotLinkDao, error) {
	mc := db.Collection(db_ns.DB_NS_EARTHLY + "robot_link")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"repoId", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"robotId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_RobotLinkDao{mc: mc}, nil
}

func (db *_RobotLinkDao) Insert(ctx context.Context, dbItem *RobotLinkDbItem) error {
	dbItem.LinkId = db.genLinkId(dbItem.RepoId, dbItem.RobotId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RobotLinkDao) genLinkId(repoId, robotId string) string {
	return fmt.Sprintf("%s:%s", repoId, robotId)
}

func (db *_RobotLinkDao) ListByRepoId(ctx context.Context, projectId string, repoIdList []string) ([]*RobotLinkDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "repoId": bson.M{"$in": repoIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*RobotLinkDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RobotLinkDao) DistinctRobotId(ctx context.Context, projectId, repoId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "robotId", bson.M{"projectId": projectId, "repoId": repoId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpItem := range tmpList {
		retList = append(retList, tmpItem.(string))
	}
	return retList, nil
}

func (db *_RobotLinkDao) Exist(ctx context.Context, projectId, repoId, robotId string) (bool, error) {
	linkId := db.genLinkId(repoId, robotId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": linkId, "projectId": projectId})
	return count > 0, err
}

func (db *_RobotLinkDao) Remove(ctx context.Context, projectId, repoId, robotId string) error {
	linkId := db.genLinkId(repoId, robotId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": linkId, "projectId": projectId})
	return err
}

func (db *_RobotLinkDao) RemoveByRobot(ctx context.Context, projectId, robotId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "robotId": robotId})
	return err
}

func (db *_RobotLinkDao) RemoveByRepo(ctx context.Context, projectId, repoId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "repoId": repoId})
	return err
}
