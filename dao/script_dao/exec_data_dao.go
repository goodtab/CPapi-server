package script_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ExecDataDbItem struct {
	ExecDataId string `bson:"_id"`
	ExecId     string `bson:"execId"`
	TimeOffset uint32 `bson:"timeOffset"`
	DataIndex  uint32 `bson:"dataIndex"`
	Data       []byte `bson:"data"`
}

func (item *ExecDataDbItem) ToExecData() *robot_script_api.ExecData {
	return &robot_script_api.ExecData{
		TimeOffset: item.TimeOffset,
		DataIndex:  item.DataIndex,
		Data:       item.Data,
	}
}

type _ExecDataDao struct {
	mc *mongo.Collection
}

func newExecDataDao(db *mongo.Database) (*_ExecDataDao, error) {
	mc := db.Collection(db_ns.DB_NS_SCRIPT + "exec_data")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"execId", 1}, {"dataIndex", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ExecDataDao{mc: mc}, nil
}

func (db *_ExecDataDao) Insert(ctx context.Context, dbItem *ExecDataDbItem) error {
	dbItem.ExecDataId = db.genExecDataId(dbItem.ExecId, dbItem.DataIndex)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ExecDataDao) genExecDataId(execId string, dataIndex uint32) string {
	return fmt.Sprintf("%s:%d", execId, dataIndex)
}

func (db *_ExecDataDao) List(ctx context.Context, execId string, fromDataIndex, toDataIndex uint32) ([]*ExecDataDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"execId": execId, "dataIndex": bson.M{"$gte": fromDataIndex, "$lt": toDataIndex}},
		options.Find().SetSort(bson.M{"dataIndex": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecDataDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExecDataDao) RemoveByExecId(ctx context.Context, execIdList []string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"execId": bson.M{"$in": execIdList}})
	return err
}
