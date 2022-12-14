package appraise_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicAppraiseInfoDbItem struct {
	Title     string `bson:"Title"`
	ProjectId string `bson:"projectId"`
}

type AppraiseInfoDbItem struct {
	AppraiseId        string                  `bson:"_id"`
	BasicInfo         BasicAppraiseInfoDbItem `bson:"basicInfo"`
	MemberUserIdList  []string                `bson:"memberUserIdList"`
	CreateUserId      string                  `bson:"createUserId"`
	CreateTime        int64                   `bson:"createTime"`
	UpdateTime        int64                   `bson:"updateTime"`
	UnVoteMemberCount uint32                  `bson:"unVoteMemberCount"`
	RemoveFlag        bool                    `bson:"removeFlag"`
}

func (item *AppraiseInfoDbItem) ToAppraiseInfo() *project_appraise_api.AppraiseInfo {
	memberList := []*project_appraise_api.MemberInfo{}
	for _, memberUserId := range item.MemberUserIdList {
		memberList = append(memberList, &project_appraise_api.MemberInfo{
			MemberUserId: memberUserId,
		})
	}
	return &project_appraise_api.AppraiseInfo{
		AppraiseId: item.AppraiseId,
		BasicInfo: &project_appraise_api.BasicAppraiseInfo{
			Title:     item.BasicInfo.Title,
			ProjectId: item.BasicInfo.ProjectId,
		},
		CreateUserId:      item.CreateUserId,
		MemberList:        memberList,
		CreateTime:        item.CreateTime,
		UpdateTime:        item.UpdateTime,
		UnVoteMemberCount: item.UnVoteMemberCount,
	}
}

type _AppraiseInfoDao struct {
	mc *mongo.Collection
}

func newAppraiseInfoDao(db *mongo.Database) (*_AppraiseInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_APPRAISE + "info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"basicInfo.projectId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AppraiseInfoDao{mc: mc}, nil
}

func (db *_AppraiseInfoDao) Insert(ctx context.Context, dbItem *AppraiseInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AppraiseInfoDao) Count(ctx context.Context, projectId string, filterRemove, removeFlag bool) (uint32, error) {
	query := bson.M{"basicInfo.projectId": projectId}
	if filterRemove {
		query["removeFlag"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_AppraiseInfoDao) List(ctx context.Context, projectId string, filterRemove, removeFlag bool, offset, limit int64) ([]*AppraiseInfoDbItem, error) {
	query := bson.M{"basicInfo.projectId": projectId}
	if filterRemove {
		query["removeFlag"] = removeFlag
	}
	cursor, err := db.mc.Find(ctx, bson.M{"basicInfo.projectId": projectId, "removeFlag": false},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppraiseInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AppraiseInfoDao) ListById(ctx context.Context, projectId string, appraiseIdList []string) ([]*AppraiseInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": appraiseIdList}, "basicInfo.projectId": projectId},
		options.Find().SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppraiseInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AppraiseInfoDao) Get(ctx context.Context, projectId, appraiseId string, filterRemove, removeFlag bool) (*AppraiseInfoDbItem, error) {
	query := bson.M{"_id": appraiseId, "basicInfo.projectId": projectId}
	if filterRemove {
		query["removeFlag"] = removeFlag
	}
	retItem := &AppraiseInfoDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_AppraiseInfoDao) Exist(ctx context.Context, projectId, appraiseId string, filterRemove, removeFlag bool) (bool, error) {
	query := bson.M{"_id": appraiseId, "basicInfo.projectId": projectId}
	if filterRemove {
		query["removeFlag"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_AppraiseInfoDao) SetRemoveFlag(ctx context.Context, projectId, appraiseId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appraiseId, "basicInfo.projectId": projectId},
		bson.M{"$set": bson.M{"removeFlag": true, "updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppraiseInfoDao) UpdateBasicInfo(ctx context.Context, projectId, appraiseId string, dbItem *BasicAppraiseInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appraiseId, "basicInfo.projectId": projectId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppraiseInfoDao) DecUnVoteCount(ctx context.Context, projectId, appraiseId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appraiseId, "basicInfo.projectId": projectId}, bson.M{"$inc": bson.M{"unVoteMemberCount": -1}})
	return err
}
