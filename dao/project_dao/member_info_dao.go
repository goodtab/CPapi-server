package project_dao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_member_api"
	"jihulab.com/linksaas/server/admin-proto-gen-go/project_admin"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type WorkSnapShotInfoDbItem struct {
	Enable   bool   `bson:"enable"`
	Interval uint32 `bson:"interval"`
}

type MemberInfoDbItem struct {
	MemberId          string                 `bson:"_id"`
	ProjectId         string                 `bson:"projectId"`
	MemberUserId      string                 `bson:"memberUserId"`
	RoleId            string                 `bson:"roleId"`
	WorkSnapShot      WorkSnapShotInfoDbItem `bson:"workSnapShot"`
	CreateTime        int64                  `bson:"createTime"`
	UpdateTime        int64                  `bson:"updateTime"`
	Leaved            bool                   `bson:"leaved"`
	LastEventId       string                 `bson:"lastEventId"`
	LastGoalId        string                 `bson:"lastGoalId"`
	LastWorkSnapShot  int64                  `bson:"lastWorkSnapShot"`
	ReminderChannelId string                 `bson:"reminderChannelId"`
}

func (item *MemberInfoDbItem) ToMemberInfo(logoUri, displayName string) *project_member_api.MemberInfo {
	return &project_member_api.MemberInfo{
		ProjectId:    item.ProjectId,
		MemberUserId: item.MemberUserId,
		RoleId:       item.RoleId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		WorkSnapShotInfo: &project_member_api.WorkSnapShotInfo{
			Enable:   item.WorkSnapShot.Enable,
			Interval: item.WorkSnapShot.Interval,
		},
		LastEventId:       item.LastEventId,
		ReminderChannelId: item.ReminderChannelId,
		LogoUri:           logoUri,
		DisplayName:       displayName,
		LastGoalId:        item.LastGoalId,
		LastGoalInfo: &project_member_api.BasicGoalInfo{
			OkrList: []*project_member_api.BasicGoalInfo_OKR{},
		},
	}
}

func (item *MemberInfoDbItem) ToMemberAdminInfo(logoUri, displayName string) *project_admin.MemberInfo {
	return &project_admin.MemberInfo{
		ProjectId:    item.ProjectId,
		MemberUserId: item.MemberUserId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		DisplayName:  displayName,
		LogoUri:      logoUri,
	}
}

type _MemberInfoDao struct {
	mc *mongo.Collection
}

func newMemberInfoDao(db *mongo.Database) (*_MemberInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "member")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}},
		},
		{
			Keys: bson.D{{"memberUserId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_MemberInfoDao{
		mc: mc,
	}, nil
}

func (db *_MemberInfoDao) Insert(ctx context.Context, dbItem *MemberInfoDbItem) error {
	memberId := db.genMemberId(dbItem.ProjectId, dbItem.MemberUserId)
	if dbItem.MemberId == "" {
		dbItem.MemberId = memberId
	} else if dbItem.MemberId != memberId {
		return errors.New("wrong member id")
	}
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MemberInfoDao) UpdateByAdmin(ctx context.Context, dbItem *MemberInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.MemberId, "projectId": dbItem.ProjectId}, bson.M{"$set": dbItem})
	return err
}

func (db *_MemberInfoDao) genMemberId(projectId, userId string) string {
	return fmt.Sprintf("%s:%s", projectId, userId)
}

func (db *_MemberInfoDao) Get(ctx context.Context, projectId, memberUserId string, filterLeave, leaveFlag bool) (*MemberInfoDbItem, error) {
	memberId := db.genMemberId(projectId, memberUserId)
	retItem := &MemberInfoDbItem{}
	query := bson.M{"_id": memberId, "projectId": projectId}
	if filterLeave {
		query["leaved"] = leaveFlag
	}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_MemberInfoDao) ListProjectByMember(ctx context.Context, memberUserId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "projectId", bson.M{"memberUserId": memberUserId, "leaved": false})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpId := range tmpList {
		retList = append(retList, tmpId.(string))
	}
	return retList, nil
}

func (db *_MemberInfoDao) ListMemberId(ctx context.Context, projectId string, filterByLeave, leaveFlag bool) ([]string, error) {
	query := bson.M{"projectId": projectId}
	if filterByLeave {
		query["leaved"] = leaveFlag
	}
	tmpList, err := db.mc.Distinct(ctx, "memberUserId", query)
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpItem := range tmpList {
		retList = append(retList, tmpItem.(string))
	}
	return retList, nil
}

func (db *_MemberInfoDao) UpdateLeaveFlag(ctx context.Context, projectId, memberUserId string, leaveFlag bool, newRoleId string) error {
	memberId := db.genMemberId(projectId, memberUserId)
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "projectId": projectId}, bson.M{"$set": bson.M{"leaved": leaveFlag, "roleId": newRoleId, "updateTime": nowTime}})
	return err
}

func (db *_MemberInfoDao) UpdateLeaveFlagByProject(ctx context.Context, projectId string, leaveFlag bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateMany(ctx, bson.M{"projectId": projectId}, bson.M{"$set": bson.M{"leaved": leaveFlag, "updateTime": nowTime}})
	return err
}

func (db *_MemberInfoDao) UpdateLastWorkSnapShot(ctx context.Context, projectId, memberUserId string) error {
	memberId := db.genMemberId(projectId, memberUserId)
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "projectId": projectId}, bson.M{"$set": bson.M{"lastWorkSnapShot": nowTime, "updateTime": nowTime}})
	return err
}

func (db *_MemberInfoDao) Exist(ctx context.Context, projectId, memberUserId string, filterLeave, leaveFlag bool) (bool, error) {
	memberId := db.genMemberId(projectId, memberUserId)
	query := bson.M{"_id": memberId, "projectId": projectId}
	if filterLeave {
		query["leaved"] = leaveFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *_MemberInfoDao) ListMember(ctx context.Context, projectId string, filterByLeave, leaveFlag bool) ([]*MemberInfoDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterByLeave {
		query["leaved"] = leaveFlag
	}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*MemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MemberInfoDao) ListMemberByProject(ctx context.Context, projectIdList []string) ([]*MemberInfoDbItem, error) {
	query := bson.M{"projectId": bson.M{"$in": projectIdList}}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*MemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MemberInfoDao) ListMemberByProjectAndUser(ctx context.Context, projectIdList []string, memberUerId string) ([]*MemberInfoDbItem, error) {
	memberIdList := []string{}
	for _, projectId := range projectIdList {
		memberId := db.genMemberId(projectId, memberUerId)
		memberIdList = append(memberIdList, memberId)
	}
	query := bson.M{"projectId": bson.M{"$in": projectIdList}, "_id": bson.M{"$in": memberIdList}}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*MemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MemberInfoDao) ListMemberById(ctx context.Context, projectId string, memberUserIdList []string) ([]*MemberInfoDbItem, error) {
	if len(memberUserIdList) == 0 {
		return []*MemberInfoDbItem{}, nil
	}
	memberIdList := []string{}
	for _, memberUserId := range memberUserIdList {
		memberId := db.genMemberId(projectId, memberUserId)
		memberIdList = append(memberIdList, memberId)
	}
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": memberIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*MemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MemberInfoDao) CountMemberById(ctx context.Context, projectId string, memberUserIdList []string) (uint32, error) {
	if len(memberUserIdList) == 0 {
		return 0, nil
	}
	memberIdList := []string{}
	for _, memberUserId := range memberUserIdList {
		memberId := db.genMemberId(projectId, memberUserId)
		memberIdList = append(memberIdList, memberId)
	}
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": memberIdList}})
	return uint32(count), err
}

func (db *_MemberInfoDao) UpdateRole(ctx context.Context, projectId, memberUserId, roleId string) error {
	memberId := db.genMemberId(projectId, memberUserId)
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "projectId": projectId, "leaved": false}, bson.M{"$set": bson.M{"roleId": roleId, "updateTime": nowTime}})
	return err
}

func (db *_MemberInfoDao) CountByRole(ctx context.Context, projectId, roleId string, filterByLeave, leaveFlag bool) (uint32, error) {
	query := bson.M{"projectId": projectId, "roleId": roleId}
	if filterByLeave {
		query["leaved"] = leaveFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	if err != nil {
		return 0, err
	}
	return uint32(count), nil
}

func (db *_MemberInfoDao) SetLastEventId(ctx context.Context, projectId, memberUserId, lastEventId string) error {
	memberId := db.genMemberId(projectId, memberUserId)
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "projectId": projectId},
		bson.M{"$set": bson.M{"lastEventId": lastEventId, "updateTime": nowTime}})
	return err
}

func (db *_MemberInfoDao) SetLastGoalId(ctx context.Context, projectId, memberUserId, lastGoalId string) error {
	memberId := db.genMemberId(projectId, memberUserId)
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "projectId": projectId},
		bson.M{"$set": bson.M{"lastGoalId": lastGoalId, "updateTime": nowTime}})
	return err
}

func (db *_MemberInfoDao) UpdateWorkSnapShot(ctx context.Context, projectId, memberUserId string, dbItem *WorkSnapShotInfoDbItem) error {
	memberId := db.genMemberId(projectId, memberUserId)
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberId, "projectId": projectId, "leaved": false},
		bson.M{"$set": bson.M{"workSnapShot": dbItem, "updateTime": nowTime}})
	return err
}
