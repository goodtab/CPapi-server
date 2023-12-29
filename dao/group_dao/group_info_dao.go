package group_dao

import (
	"context"
	"regexp"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/group_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GroupInfoDbItem struct {
	GroupId             string `bson:"_id"`
	GroupName           string `bson:"groupName"`
	IconFileId          string `bson:"iconFileId"`
	GroupDesc           string `bson:"groupDesc"`
	PubGroup            bool   `bson:"pubGroup"`
	FsId                string `bson:"fsId"`
	CanAddPostForNew    bool   `bson:"canAddPostForNew"`
	CanAddCommentForNew bool   `bson:"canAddCommentForNew"`
	MemberCount         uint32 `bson:"memberCount"`
	PostCount           uint32 `bson:"postCount"`
	OwnerUserId         string `bson:"ownerUserId"`
	CreateTime          int64  `bson:"createTime"`
	UpdateTime          int64  `bson:"updateTime"`
	LastPostTime        int64  `bson:"lastPostTime"`
}

func (item *GroupInfoDbItem) ToGroupInfo() *group_api.GroupInfo {
	return &group_api.GroupInfo{
		GroupId:             item.GroupId,
		GroupName:           item.GroupName,
		IconFileId:          item.IconFileId,
		GroupDesc:           item.GroupDesc,
		PubGroup:            item.PubGroup,
		FsId:                item.FsId,
		CanAddPostForNew:    item.CanAddPostForNew,
		CanAddCommentForNew: item.CanAddCommentForNew,
		MemberCount:         item.MemberCount,
		PostCount:           item.PostCount,
		OwnerUserId:         item.OwnerUserId,
		CreateTime:          item.CreateTime,
		UpdateTime:          item.UpdateTime,
		LastPostTime:        item.LastPostTime,
	}
}

type _GroupInfoDao struct {
	mc *mongo.Collection
}

func newGroupInfoDao(db *mongo.Database) (*_GroupInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_GroupInfoDao{mc: mc}, nil
}

func (db *_GroupInfoDao) Insert(ctx context.Context, dbItem *GroupInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_GroupInfoDao) Exist(ctx context.Context, groupId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": groupId})
	return count > 0, err
}

func (db *_GroupInfoDao) Get(ctx context.Context, groupId string) (*GroupInfoDbItem, error) {
	retItem := &GroupInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": groupId}).Decode(retItem)
	return retItem, err
}

func (db *_GroupInfoDao) CountByAdmin(ctx context.Context, filterByPub, filterByKeyword bool, keyword string) (uint32, error) {
	query := bson.M{}
	if filterByPub {
		query["pubGroup"] = true
	}
	if filterByKeyword {
		query["groupName"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(keyword),
			Options: "i",
		}
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_GroupInfoDao) ListByAdmin(ctx context.Context, filterByPub, filterByKeyword bool, keyword string, offset, limit int64) ([]*GroupInfoDbItem, error) {
	query := bson.M{}
	if filterByPub {
		query["pubGroup"] = true
	}
	if filterByKeyword {
		query["groupName"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(keyword),
			Options: "i",
		}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*GroupInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_GroupInfoDao) ListById(ctx context.Context, groupIdList []string) ([]*GroupInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": groupIdList}}, options.Find().SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*GroupInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_GroupInfoDao) ClearOwner(ctx context.Context, groupId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{"ownerUserId": ""}})
	return err
}

func (db *_GroupInfoDao) UpdateOwner(ctx context.Context, groupId, ownerUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{"ownerUserId": ownerUserId}})
	return err
}

func (db *_GroupInfoDao) UpdatePub(ctx context.Context, groupId string, pubGroup bool) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{"pubGroup": pubGroup}})
	return err
}

func (db *_GroupInfoDao) UpdateInfo(ctx context.Context, groupId, groupName, iconFileId, groupDesc string, canAddPostForNew, canAddCommentForNew bool, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{
		"groupName":           groupName,
		"iconFileId":          iconFileId,
		"groupDesc":           groupDesc,
		"canAddPostForNew":    canAddPostForNew,
		"canAddCommentForNew": canAddCommentForNew,
		"updateTime":          updateTime,
	}})
	return err
}

func (db *_GroupInfoDao) UpdateMemberCount(ctx context.Context, groupId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{
		"memberCount": count,
	}})
	return err
}

func (db *_GroupInfoDao) UpdatePostCount(ctx context.Context, groupId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{
		"postCount": count,
	}})
	return err
}

func (db *_GroupInfoDao) UpdateLastPostTime(ctx context.Context, groupId string, timeStamp int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": groupId}, bson.M{"$set": bson.M{
		"lastPostTime": timeStamp,
	}})
	return err
}
