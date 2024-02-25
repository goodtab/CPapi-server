package idea_dao

import (
	"context"
	"regexp"
	"time"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type IdeaInStoreDbItem struct {
	IdeaId      string          `bson:"_id"`
	BasicInfo   BasicIdeaDbItem `bson:"basicInfo"`
	IdeaStoreId string          `bson:"ideaStoreId"`
	TimeStamp   int64           `bson:"timeStamp"`
}

func (item *IdeaInStoreDbItem) ToIdeaInStore() *project_idea_api.IdeaInStore {
	return &project_idea_api.IdeaInStore{
		IdeaId: item.IdeaId,
		BasicInfo: &project_idea_api.BasicIdea{
			Title:       item.BasicInfo.Title,
			Content:     item.BasicInfo.Content,
			KeywordList: item.BasicInfo.KeywordList,
		},
		IdeaStoreId: item.IdeaStoreId,
	}
}

type _StoreIdeaDao struct {
	mc *mongo.Collection
}

func newStoreIdeaDao(db *mongo.Database) (*_StoreIdeaDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_IDEA + "idea_in_store")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"ideaStoreId", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_StoreIdeaDao{mc: mc}, nil
}

func (db *_StoreIdeaDao) Insert(ctx context.Context, dbItem *IdeaInStoreDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_StoreIdeaDao) Exist(ctx context.Context, ideaId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": ideaId})
	return count > 0, err
}

func (db *_StoreIdeaDao) Get(ctx context.Context, ideaId string) (*IdeaInStoreDbItem, error) {
	retItem := &IdeaInStoreDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": ideaId}).Decode(retItem)
	return retItem, err
}

func (db *_StoreIdeaDao) Remove(ctx context.Context, ideaId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": ideaId})
	return err
}

func (db *_StoreIdeaDao) Count(ctx context.Context, listParam *project_idea_api.ListIdeaParam) (uint32, error) {
	query := db.genListQuery(listParam)
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_StoreIdeaDao) List(ctx context.Context, listParam *project_idea_api.ListIdeaParam, offset, limit int64) ([]*IdeaInStoreDbItem, error) {
	query := db.genListQuery(listParam)
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*IdeaInStoreDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_StoreIdeaDao) genListQuery(listParam *project_idea_api.ListIdeaParam) bson.M {
	query := bson.M{}
	if listParam.FilterByKeyword {
		if listParam.KeywordSearchType == project_idea_api.KEYWORD_SEARCH_TYPE_KEYWORD_SEARCH_AND {
			query["basicInfo.keywordList"] = bson.M{"$all": listParam.KeywordList}
		} else if listParam.KeywordSearchType == project_idea_api.KEYWORD_SEARCH_TYPE_KEYWORD_SEARCH_OR {
			query["basicInfo.keywordList"] = bson.M{"$in": listParam.KeywordList}
		}
	}
	if listParam.FilterByGroupOrStoreId {
		query["ideaStoreId"] = listParam.GroupOrStoreId
	}
	if listParam.FilterByTitleKeyword {
		query["basicInfo.title"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(listParam.TitleKeyword),
			Options: "i",
		}
	}
	return query
}

func (db *_StoreIdeaDao) UpdateBasicInfo(ctx context.Context, ideaId string, dbItem *BasicIdeaDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": ideaId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "timeStamp": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_StoreIdeaDao) UpdateIdeaStore(ctx context.Context, ideaId, ideaStoreId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": ideaId},
		bson.M{"$set": bson.M{"ideaStoreId": ideaStoreId}})
	return err
}
