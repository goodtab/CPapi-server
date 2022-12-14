package earthly_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ArtifactInfoDbItem struct {
	ArtifactId string `bson:"_id"`
	ExecId     string `bson:"execId"`
	FileId     string `bson:"fileId"`
	FileName   string `bson:"fileName"`
}

func (item *ArtifactInfoDbItem) ToArtifactInfo() *robot_earthly_api.ArtifactInfo {
	return &robot_earthly_api.ArtifactInfo{
		FileId:   item.FileId,
		FileName: item.FileName,
	}
}

type _ArtifactDao struct {
	mc *mongo.Collection
}

func newArtifactDao(db *mongo.Database) (*_ArtifactDao, error) {
	mc := db.Collection(db_ns.DB_NS_EARTHLY + "artifact")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"execId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ArtifactDao{mc: mc}, nil
}

func (db *_ArtifactDao) Insert(ctx context.Context, dbItem *ArtifactInfoDbItem) error {
	dbItem.ArtifactId = db.genArtifactId(dbItem.ExecId, dbItem.FileId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ArtifactDao) genArtifactId(execId, fileId string) string {
	return fmt.Sprintf("%s:%s", execId, fileId)
}

func (db *_ArtifactDao) ListByExecId(ctx context.Context, execIdList []string) ([]*ArtifactInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"execId": bson.M{"$in": execIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*ArtifactInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
