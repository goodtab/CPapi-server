package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type PipeLinePermDbItem struct {
	UpdateForAll          bool     `bson:"updateForAll"`
	ExtraUpdateUserIdList []string `bson:"extraUpdateUserIdList"`
	ExecForAll            bool     `bson:"execForAll"`
	ExtraExecUserIdList   []string `bson:"extraExecUserIdList"`
}

type PipeLineIndexDbItem struct {
	PipeLineId   string             `bson:"_id"`
	ProjectId    string             `bson:"projectId"`
	PipeLineName string             `bson:"pipeLineName"`
	PlatForm     uint32             `bson:"platForm"`
	CreateUserId string             `bson:"createUserId"`
	CreateTime   int64              `bson:"createTime"`
	UpdateTime   int64              `bson:"updateTime"`
	PipeLinePerm PipeLinePermDbItem `bson:"pipeLinePerm"`
}

type _PipeLineIndexDao struct {
	mc *mongo.Collection
}

func newPipeLineIndexDao(db *mongo.Database) (*_PipeLineIndexDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "pipeline_index")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", -1}},
	})
	if err != nil {
		return nil, err
	}
	return &_PipeLineIndexDao{mc: mc}, nil
}

func (db *_PipeLineIndexDao) Insert(ctx context.Context, dbItem *PipeLineIndexDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_PipeLineIndexDao) Exist(ctx context.Context, projectId, pipeLineId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": pipeLineId})
	return count > 0, err
}

func (db *_PipeLineIndexDao) Get(ctx context.Context, projectId, pipeLineId string) (*PipeLineIndexDbItem, error) {
	retItem := &PipeLineIndexDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}).Decode(retItem)
	return retItem, err
}

func (db *_PipeLineIndexDao) Remove(ctx context.Context, projectId, pipeLineId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId})
	return err
}

func (db *_PipeLineIndexDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_PipeLineIndexDao) List(ctx context.Context, projectId string, filterByWatch bool, watchPipeLineIdList []string, offset, limit int64) ([]*PipeLineIndexDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterByWatch {
		query["_id"] = bson.M{"$in": watchPipeLineIdList}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*PipeLineIndexDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PipeLineIndexDao) ListById(ctx context.Context, projectId string, pipeLineIdList []string) ([]*PipeLineIndexDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": pipeLineIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*PipeLineIndexDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PipeLineIndexDao) UpdateTime(ctx context.Context, projectId, pipeLineId, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}, bson.M{"$set": bson.M{
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}

func (db *_PipeLineIndexDao) UpdatePerm(ctx context.Context, projectId, pipeLineId string, dbItem *PipeLinePermDbItem, updateUserId string) error {
	//千万不要更新updateTime属性
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}, bson.M{"$set": bson.M{
		"pipeLinePerm": dbItem,
		"updateUserId": updateUserId,
	}})
	return err
}

func (db *_PipeLineIndexDao) UpdateName(ctx context.Context, projectId, pipeLineId, pipeLineName, updateUserId string) error {
	//千万不要更新updateTime属性
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}, bson.M{"$set": bson.M{
		"pipeLineName": pipeLineName,
		"updateUserId": updateUserId,
	}})
	return err
}

func (db *_PipeLineIndexDao) UpdatePlatForm(ctx context.Context, projectId, pipeLineId string, platForm uint32, updateUserId string) error {
	//千万不要更新updateTime属性
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}, bson.M{"$set": bson.M{
		"platForm":     platForm,
		"updateUserId": updateUserId,
	}})
	return err
}
