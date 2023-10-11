package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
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
	GitUrl       string             `bson:"gitUrl"`
	CreateUserId string             `bson:"createUserId"`
	CreateTime   int64              `bson:"createTime"`
	UpdateUserId string             `bson:"updateUserId"`
	UpdateTime   int64              `bson:"updateTime"`
	PipeLinePerm PipeLinePermDbItem `bson:"pipeLinePerm"`
}

func (item *PipeLineIndexDbItem) ToSimplePipeLine() *project_cicd_api.SimplePipeLine {
	return &project_cicd_api.SimplePipeLine{
		PipeLineId:   item.PipeLineId,
		PipeLineName: item.PipeLineName,
		PlatForm:     project_cicd_api.PLATFORM_TYPE(item.PlatForm),
		GitUrl:       item.GitUrl,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateUserId: item.UpdateUserId,
		UpdateTime:   item.UpdateTime,
		PipeLinePerm: &project_cicd_api.PipeLinePerm{
			UpdateForAll:          item.PipeLinePerm.UpdateForAll,
			ExtraUpdateUserIdList: item.PipeLinePerm.ExtraUpdateUserIdList,
			ExecForAll:            item.PipeLinePerm.ExecForAll,
			ExtraExecUserIdList:   item.PipeLinePerm.ExtraExecUserIdList,
		},
	}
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

func (db *_PipeLineIndexDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*PipeLineIndexDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*PipeLineIndexDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PipeLineIndexDao) Update(ctx context.Context, projectId, pipeLineId, pipeLineName, gitUrl string, platForm uint32, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}, bson.M{"$set": bson.M{
		"pipeLineName": pipeLineName,
		"platForm":     platForm,
		"gitUrl":       gitUrl,
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}

func (db *_PipeLineIndexDao) UpdatePerm(ctx context.Context, projectId, pipeLineId string, dbItem *PipeLinePermDbItem) error {
	//千万不要更新updateTime属性
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": pipeLineId}, bson.M{"$set": bson.M{
		"pipeLinePerm": dbItem,
	}})
	return err
}
