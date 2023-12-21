package group_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/group_member_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GroupMemberPermDbItem struct {
	CanInvite        bool `bson:"canInvite"`
	CanListMember    bool `bson:"canListMember"`
	CanRemoveMember  bool `bson:"canRemoveMember"`
	CanUpdateMember  bool `bson:"canUpdateMember"`
	CanAddPost       bool `bson:"canAddPost"`
	CanUpdatePost    bool `bson:"canUpdatePost"`
	CanRemovePost    bool `bson:"canRemovePost"`
	CanMarkEssence   bool `bson:"canMarkEssence"`
	CanAddComment    bool `bson:"canAddComment"`
	CanRemoveComment bool `bson:"canRemoveComment"`
	CanUpdateComment bool `bson:"canUpdateComment"`
}

type GroupMemberInfoDbItem struct {
	MemberId     string                `bson:"_id"` //自动生成
	MemberUserId string                `bson:"memberUserId"`
	GroupId      string                `bson:"groupId"`
	Perm         GroupMemberPermDbItem `bson:"perm"`
	JoinTime     int64                 `bson:"joinTime"`
	LastViewTime int64                 `bson:"lastViewTime"`
}

func (item *GroupMemberInfoDbItem) ToGroupMemberInfo() *group_member_api.GroupMemberInfo {
	return &group_member_api.GroupMemberInfo{
		MemberUserId: item.MemberUserId,
		Perm: &group_member_api.GroupMemberPerm{
			CanInvite:        item.Perm.CanInvite,
			CanListMember:    item.Perm.CanListMember,
			CanRemoveMember:  item.Perm.CanRemoveMember,
			CanUpdateMember:  item.Perm.CanUpdateMember,
			CanAddPost:       item.Perm.CanAddPost,
			CanUpdatePost:    item.Perm.CanUpdatePost,
			CanRemovePost:    item.Perm.CanRemovePost,
			CanMarkEssence:   item.Perm.CanMarkEssence,
			CanAddComment:    item.Perm.CanAddComment,
			CanRemoveComment: item.Perm.CanRemoveComment,
			CanUpdateComment: item.Perm.CanUpdateComment,
		},
		JoinTime: item.JoinTime,
	}
}

type _MemberDao struct {
	mc *mongo.Collection
}

func newMemberDao(db *mongo.Database) (*_MemberDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "member")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"groupId", 1}, {"joinTime", 1}},
		},
		{
			Keys: bson.D{{"memberUserId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_MemberDao{mc: mc}, nil
}

func (db *_MemberDao) Insert(ctx context.Context, dbItem *GroupMemberInfoDbItem) error {
	dbItem.MemberId = db.genMemberId(dbItem.GroupId, dbItem.MemberUserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MemberDao) genMemberId(groupId, memberUserId string) string {
	return fmt.Sprintf("%s:%s", groupId, memberUserId)
}

func (db *_MemberDao) Exist(ctx context.Context, groupId, memberUserId string) (bool, error) {
	memberId := db.genMemberId(groupId, memberUserId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": memberId, "groupId": groupId})
	return count > 0, err
}

func (db *_MemberDao) Get(ctx context.Context, groupId, memberUserId string) (*GroupMemberInfoDbItem, error) {
	memberId := db.genMemberId(groupId, memberUserId)
	retItem := &GroupMemberInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": memberId, "groupId": groupId}).Decode(retItem)
	return retItem, err
}

func (db *_MemberDao) CountByGroup(ctx context.Context, groupId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"groupId": groupId})
	return uint32(count), err
}

func (db *_MemberDao) ListByGroup(ctx context.Context, groupId string, offset, limit int64) ([]*GroupMemberInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"groupId": groupId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"joinTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*GroupMemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MemberDao) ListByGroupAndMember(ctx context.Context, groupIdList []string, memberUserId string) ([]*GroupMemberInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"groupId": bson.M{"$in": groupIdList}, "memberUserId": memberUserId})
	if err != nil {
		return nil, err
	}
	retList := []*GroupMemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MemberDao) DistinctGroupId(ctx context.Context, memberUserId string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "groupId", bson.M{"memberUserId": memberUserId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}

func (db *_MemberDao) Remove(ctx context.Context, groupId, memberUserId string) error {
	memberId := db.genMemberId(groupId, memberUserId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": memberId, "groupId": groupId})
	return err
}

func (db *_MemberDao) RemoveByGroup(ctx context.Context, groupId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"groupId": groupId})
	return err
}

func (db *_MemberDao) UpdatePerm(ctx context.Context, groupId, memberUserId string, dbItem *GroupMemberPermDbItem) error {
	memberId := db.genMemberId(groupId, memberUserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "groupId": groupId}, bson.M{"$set": bson.M{"perm": dbItem}})
	return err
}

func (db *_MemberDao) UpdateLastViewTime(ctx context.Context, groupId, memberUserId string, lastViewTime int64) error {
	memberId := db.genMemberId(groupId, memberUserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "groupId": groupId}, bson.M{"$set": bson.M{"lastViewTime": lastViewTime}})
	return err
}
