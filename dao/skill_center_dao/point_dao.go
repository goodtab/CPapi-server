package skill_center_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SkillPointInfoDbItem struct {
	PointId         string `bson:"_id"`
	PointName       string `bson:"pointName"`
	ParentFolderId  string `bson:"parentFolderId"`
	CateId          string `bson:"cateId"`
	Weight          uint32 `bson:"weight"`
	FullPointName   string `bson:"fullPointName"`
	TotalLearnCount uint32 `bson:"totalLearnCount"`
	CreateTime      int64  `bson:"createTime"`
	UpdateTime      int64  `bson:"updateTime"`
}

func (item *SkillPointInfoDbItem) ToSkillPointInfo() *skill_center_api.SkillPointInfo {
	return &skill_center_api.SkillPointInfo{
		PointId:         item.PointId,
		PointName:       item.PointName,
		ParentFolderId:  item.ParentFolderId,
		CateId:          item.CateId,
		Weight:          item.Weight,
		FullPointName:   item.FullPointName,
		TotalLearnCount: item.TotalLearnCount,
		CreateTime:      item.CreateTime,
		UpdateTime:      item.UpdateTime,
	}
}

type _PointDao struct {
	mc *mongo.Collection
}

func newPointDao(db *mongo.Database) (*_PointDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_CENTER + "point")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"cateId", 1}, {"parentFolderId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_PointDao{mc: mc}, nil
}

func (db *_PointDao) Insert(ctx context.Context, dbItem *SkillPointInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_PointDao) Exist(ctx context.Context, cateId, pointId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId, "_id": pointId})
	return count > 0, err
}

func (db *_PointDao) Get(ctx context.Context, cateId, pointId string) (*SkillPointInfoDbItem, error) {
	retItem := &SkillPointInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"cateId": cateId, "_id": pointId}).Decode(retItem)
	return retItem, err
}

func (db *_PointDao) Remove(ctx context.Context, cateId, pointId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"cateId": cateId, "_id": pointId})
	return err
}

func (db *_PointDao) Count(ctx context.Context, cateId string, filterByParentFolderId bool, parentFolderId string) (uint32, error) {
	query := bson.M{"cateId": cateId}
	if filterByParentFolderId {
		query["parentFolderId"] = parentFolderId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_PointDao) CountByCateId(ctx context.Context, cateIdList []string) (uint32, error) {
	if len(cateIdList) == 0 {
		return 0, nil
	}
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": bson.M{"$in": cateIdList}})
	return uint32(count), err
}

func (db *_PointDao) List(ctx context.Context, cateId string, filterByParentFolderId bool, parentFolderId string) ([]*SkillPointInfoDbItem, error) {
	query := bson.M{"cateId": cateId}
	if filterByParentFolderId {
		query["parentFolderId"] = parentFolderId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.D{{"weight", -1}, {"createTime", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*SkillPointInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PointDao) ListById(ctx context.Context, pointIdList []string) ([]*SkillPointInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": pointIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*SkillPointInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PointDao) Update(ctx context.Context, cateId, pointId, pointName string, weight uint32, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": pointId},
		bson.M{"$set": bson.M{"pointName": pointName, "weight": weight, "updateTime": updateTime}})
	return err
}

func (db *_PointDao) UpdateParentFolder(ctx context.Context, cateId, pointId, parentFolderId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": pointId},
		bson.M{"$set": bson.M{"parentFolderId": parentFolderId}})
	return err
}

func (db *_PointDao) UpdateFullPointName(ctx context.Context, cateId, pointId, fullPointName string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": pointId},
		bson.M{"$set": bson.M{"fullPointName": fullPointName}})
	return err
}

func (db *_PointDao) UpdateTotalLearnCount(ctx context.Context, cateId, pointId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": pointId},
		bson.M{"$set": bson.M{"totalLearnCount": count}})
	return err
}
