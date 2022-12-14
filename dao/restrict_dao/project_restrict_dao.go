package restrict_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/admin-proto-gen-go/project_admin"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ProjectRestrictDbItem struct {
	ProjectId        string `bson:"_id"`
	MaxOpenChannel   uint32 `bson:"maxOpenChannel"`
	MaxMemberCount   uint32 `bson:"maxMemberCount"`
	MaxDocSpaceCount uint32 `bson:"maxDocSpaceCount"`
	MaxDocCount      uint32 `bson:"maxDocCount"`
}

func (item *ProjectRestrictDbItem) ToProjectRestrict() *project_admin.ProjectRestrict {
	return &project_admin.ProjectRestrict{
		ProjectId:        item.ProjectId,
		MaxOpenChannel:   item.MaxOpenChannel,
		MaxMemberCount:   item.MaxMemberCount,
		MaxDocSpaceCount: item.MaxDocSpaceCount,
		MaxDocCount:      item.MaxDocCount,
	}
}

type _ProjectRestrictDao struct {
	mc *mongo.Collection
}

func newProjectRestrictDao(db *mongo.Database) (*_ProjectRestrictDao, error) {
	mc := db.Collection(db_ns.DB_NS_RESTRICT + "project")
	return &_ProjectRestrictDao{mc: mc}, nil
}

func (db *_ProjectRestrictDao) Set(ctx context.Context, dbItem *ProjectRestrictDbItem) error {
	_, err := db.mc.UpdateByID(ctx, dbItem.ProjectId, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_ProjectRestrictDao) Exist(ctx context.Context, projectId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": projectId})
	return count > 0, err
}

func (db *_ProjectRestrictDao) Get(ctx context.Context, projectId string) (*ProjectRestrictDbItem, error) {
	retItem := &ProjectRestrictDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ProjectRestrictDao) ListById(ctx context.Context, projectIdList []string) ([]*ProjectRestrictDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": projectIdList})
	if err != nil {
		return nil, err
	}
	retList := []*ProjectRestrictDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ProjectRestrictDao) Remove(ctx context.Context, projectId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": projectId})
	return err
}
