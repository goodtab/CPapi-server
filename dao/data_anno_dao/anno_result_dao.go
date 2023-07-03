package data_anno_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/data_anno_task_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type AnnoResultDbItem struct {
	ResultId      string `bson:"_id"`
	AnnoProjectId string `bson:"annoProjectId"`
	MemberUserId  string `bson:"memberUserId"`
	ResourceId    string `bson:"resourceId"`
	ResultType    uint32 `bson:"resultType"`
	ResultData    []byte `bson:"resultData"`
	Done          bool   `bson:"done"`
}

func (item *AnnoResultDbItem) ToAnnoResult() (*data_anno_task_api.AnnoResult, error) {
	res := &data_anno_task_api.BaseAnnoResult{}
	err := proto.Unmarshal(item.ResultData, res)
	if err != nil {
		return nil, err
	}
	return &data_anno_task_api.AnnoResult{
		BaseInfo: &data_anno_task_api.BaseAnnoResult{
			ResultType:    data_anno_task_api.ANNO_RESULT_TYPE(item.ResultType),
			AnnoProjectId: item.AnnoProjectId,
			MemberUserId:  item.AnnoProjectId,
			ResourceId:    item.ResourceId,
			Result:        res.Result,
		},
		Done: item.Done,
	}, nil
}

type _AnnoResultDao struct {
	mc *mongo.Collection
}

func newAnnoResultDao(db *mongo.Database) (*_AnnoResultDao, error) {
	mc := db.Collection(db_ns.DB_NS_DATA_ANNO + "result")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"annoProjectId", 1}, {"memberUserId", 1}},
		},
		{
			Keys: bson.D{{"annoProjectId", 1}, {"resourceId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_AnnoResultDao{mc: mc}, nil
}

func (db *_AnnoResultDao) Insert(ctx context.Context, dbItem *AnnoResultDbItem) error {
	dbItem.ResultId = db.genResultId(dbItem.AnnoProjectId, dbItem.MemberUserId, dbItem.ResourceId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AnnoResultDao) genResultId(annoProjectId, memberUserId, resourceId string) string {
	return fmt.Sprintf("%s:%s:%s", annoProjectId, memberUserId, resourceId)
}

func (db *_AnnoResultDao) Exist(ctx context.Context, annoProjectId, memberUserId, resourceId string) (bool, error) {
	resultId := db.genResultId(annoProjectId, memberUserId, resourceId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": resultId, "annoProjectId": annoProjectId})
	return count > 0, err
}

func (db *_AnnoResultDao) Update(ctx context.Context, annoProjectId, memberUserId, resourceId string, resultData []byte) error {
	resultId := db.genResultId(annoProjectId, memberUserId, resourceId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": resultId, "annoProjectId": annoProjectId}, bson.M{"$set": bson.M{"resultData": resultData}})
	return err
}
func (db *_AnnoResultDao) UpdateDone(ctx context.Context, annoProjectId, memberUserId, resourceId string, done bool) error {
	resultId := db.genResultId(annoProjectId, memberUserId, resourceId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": resultId, "annoProjectId": annoProjectId}, bson.M{"$set": bson.M{"done": done}})
	return err
}

func (db *_AnnoResultDao) Get(ctx context.Context, annoProjectId, memberUserId, resourceId string) (*AnnoResultDbItem, error) {
	retItem := &AnnoResultDbItem{}
	resultId := db.genResultId(annoProjectId, memberUserId, resourceId)
	err := db.mc.FindOne(ctx, bson.M{"_id": resultId, "annoProjectId": annoProjectId}).Decode(retItem)
	return retItem, err
}

func (db *_AnnoResultDao) RemoveByMember(ctx context.Context, annoProjectId, memberUserId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"annoProjectId": annoProjectId, "memberUserId": memberUserId})
	return err
}

func (db *_AnnoResultDao) RemoveByResource(ctx context.Context, annoProjectId, resourceId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"annoProjectId": annoProjectId, "resourceId": resourceId})
	return err
}
