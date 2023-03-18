package idea_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_idea_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicIdeaTagDbItem struct {
	TagName  string `bson:"tagName"`
	TagColor string `bson:"tagColor"`
}

type IdeaTagDbItem struct {
	TagId        string             `bson:"_id"`
	ProjectId    string             `bson:"projectId"`
	BasicInfo    BasicIdeaTagDbItem `bson:"basicInfo"`
	CreateUserId string             `bson:"createUserId"`
	CreateTime   int64              `bson:"createTime"`
	UpdateTime   int64              `bson:"updateTime"`
}

func (item *IdeaTagDbItem) ToIdeaTag() *project_idea_api.IdeaTag {
	return &project_idea_api.IdeaTag{
		TagId: item.TagId,
		BasicInfo: &project_idea_api.BasicIdeaTag{
			TagName:  item.BasicInfo.TagName,
			TagColor: item.BasicInfo.TagColor,
		},
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
	}
}

type _IdeaTagDao struct {
	mc *mongo.Collection
}

func newIdeaTagDao(db *mongo.Database) (*_IdeaTagDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_IDEA + "tag")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_IdeaTagDao{mc: mc}, nil
}

func (db *_IdeaTagDao) Insert(ctx context.Context, dbItem *IdeaTagDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_IdeaTagDao) UpdateBasicInfo(ctx context.Context, projectId, tagId string, dbItem *BasicIdeaTagDbItem, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": tagId, "projectId": projectId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "updateTime": updateTime}})
	return err
}

func (db *_IdeaTagDao) Exist(ctx context.Context, projectId, tagId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": tagId, "projectId": projectId})
	return count > 0, err
}

func (db *_IdeaTagDao) Get(ctx context.Context, projectId, tagId string) (*IdeaTagDbItem, error) {
	retItem := &IdeaTagDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": tagId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_IdeaTagDao) Remove(ctx context.Context, projectId, tagId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": tagId, "projectId": projectId})
	return err
}

func (db *_IdeaTagDao) List(ctx context.Context, projectId string) ([]*IdeaTagDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*IdeaTagDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_IdeaTagDao) ListById(ctx context.Context, projectId string, tagIdList []string) ([]*IdeaTagDbItem, error) {
	if len(tagIdList) == 0 {
		return []*IdeaTagDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": tagIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*IdeaTagDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_IdeaTagDao) CountById(ctx context.Context, projectId string, tagIdList []string) (uint32, error) {
	if len(tagIdList) == 0 {
		return 0, nil
	}
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": tagIdList}})
	return uint32(count), err
}
