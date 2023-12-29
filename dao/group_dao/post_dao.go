package group_dao

import (
	"context"
	"regexp"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/group_post_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PostKeyInfoDbItem struct {
	PostId       string   `bson:"_id"`
	GroupId      string   `bson:"groupId"`
	Title        string   `bson:"title"`
	TagList      []string `bson:"tagList"`
	Essence      bool     `bson:"essence"`
	CommentCount uint32   `bson:"commentCount"`
	CreateUserId string   `bson:"createUserId"`
	CreateTime   int64    `bson:"createTime"`
	UpdateUserId string   `bson:"updateUserId"`
	UpdateTime   int64    `bson:"updateTime"`
}

func (item *PostKeyInfoDbItem) ToPostKeyInfo() *group_post_api.PostKeyInfo {
	return &group_post_api.PostKeyInfo{
		PostId:       item.PostId,
		GroupId:      item.GroupId,
		Title:        item.Title,
		TagList:      item.TagList,
		Essence:      item.Essence,
		CommentCount: item.CommentCount,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateUserId: item.UpdateUserId,
		UpdateTime:   item.UpdateTime,
	}
}

type _PostDao struct {
	mc *mongo.Collection
}

func newPostDao(db *mongo.Database) (*_PostDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "post")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"groupId", 1}, {"createTime", -1}},
		},
		{
			Keys: bson.D{{"groupId", 1}, {"tagList", 1}, {"createTime", -1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_PostDao{mc: mc}, nil
}

func (db *_PostDao) Insert(ctx context.Context, dbItem *PostKeyInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_PostDao) Exist(ctx context.Context, postId, groupId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": postId, "groupId": groupId})
	return count > 0, err
}

func (db *_PostDao) Get(ctx context.Context, postId, groupId string) (*PostKeyInfoDbItem, error) {
	retItem := &PostKeyInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": postId, "groupId": groupId}).Decode(retItem)
	return retItem, err
}

func (db *_PostDao) Remove(ctx context.Context, postId, groupId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": postId, "groupId": groupId})
	return err
}

func (db *_PostDao) Count(ctx context.Context, groupId string, listParam *group_post_api.ListPostParam) (uint32, error) {
	query := bson.M{"groupId": groupId}
	if listParam.FilterEssence {
		query["essence"] = true
	}
	if listParam.FilterByTag {
		query["tagList"] = listParam.Tag
	}
	if listParam.FilterByKeyword {
		query["title"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(listParam.Keyword),
			Options: "i",
		}
	}

	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_PostDao) List(ctx context.Context, groupId string, listParam *group_post_api.ListPostParam, offset, limit int64) ([]*PostKeyInfoDbItem, error) {
	query := bson.M{"groupId": groupId}
	if listParam.FilterEssence {
		query["essence"] = true
	}
	if listParam.FilterByTag {
		query["tagList"] = listParam.Tag
	}
	if listParam.FilterByKeyword {
		query["title"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(listParam.Keyword),
			Options: "i",
		}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*PostKeyInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PostDao) ListById(ctx context.Context, postIdList []string) ([]*PostKeyInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": postIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*PostKeyInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PostDao) UpdateTitle(ctx context.Context, postId, groupId, title, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": postId, "groupId": groupId}, bson.M{"$set": bson.M{
		"title":        title,
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}

func (db *_PostDao) UpdateTagList(ctx context.Context, postId, groupId string, tagList []string, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": postId, "groupId": groupId}, bson.M{"$set": bson.M{
		"tagList":      tagList,
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}

func (db *_PostDao) UpdateEssence(ctx context.Context, postId, groupId string, essence bool) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": postId, "groupId": groupId}, bson.M{"$set": bson.M{
		"essence": essence,
	}})
	return err
}

func (db *_PostDao) UpdateCommentCount(ctx context.Context, postId, groupId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": postId, "groupId": groupId}, bson.M{"$set": bson.M{
		"commentCount": count,
	}})
	return err
}
