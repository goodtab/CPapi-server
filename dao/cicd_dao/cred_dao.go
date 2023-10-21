package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type KeyCredDbItem struct {
	PrivateKey string `bson:"privateKey"`
}

type PasswordCredDbItem struct {
	UserName string `bson:"userName"`
	Password string `bson:"password"`
}

type CredentialDbItem struct {
	CredentialId   string              `bson:"_id"`
	ProjectId      string              `bson:"projectId"`
	CredentialName string              `bson:"credentialName"`
	CredentialType uint32              `bson:"credentialType"`
	KeyCred        *KeyCredDbItem      `bson:"keyCred"`
	PasswordCred   *PasswordCredDbItem `bson:"passwordCred"`
	TimeStamp      int64               `bson:"timeStamp"`
}

func (item *CredentialDbItem) ToCredential() *project_cicd_api.Credential {
	ret := &project_cicd_api.Credential{
		CredentialId:   item.CredentialId,
		CredentialName: item.CredentialName,
		CredentialType: project_cicd_api.CREDENTIAL_TYPE(item.CredentialType),
	}
	if item.CredentialType == uint32(project_cicd_api.CREDENTIAL_TYPE_CREDENTIAL_TYPE_KEY) {
		ret.Cred = &project_cicd_api.Credential_KeyCred{
			KeyCred: &project_cicd_api.KeyCredential{
				PrivateKey: item.KeyCred.PrivateKey,
			},
		}
	} else if item.CredentialType == uint32(project_cicd_api.CREDENTIAL_TYPE_CREDENTIAL_TYPE_PASSWORD) {
		ret.Cred = &project_cicd_api.Credential_PasswordCred{
			PasswordCred: &project_cicd_api.PasswordCredential{
				UserName: item.PasswordCred.UserName,
				Password: item.PasswordCred.Password,
			},
		}
	}
	return ret
}

func (item *CredentialDbItem) ToSimpleCredential() *project_cicd_api.SimpleCredential {
	return &project_cicd_api.SimpleCredential{
		CredentialId:   item.CredentialId,
		CredentialName: item.CredentialName,
		CredentialType: project_cicd_api.CREDENTIAL_TYPE(item.CredentialType),
	}
}

type _CredDao struct {
	mc *mongo.Collection
}

func newCredDao(db *mongo.Database) (*_CredDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "cred")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_CredDao{mc: mc}, nil
}

func (db *_CredDao) Insert(ctx context.Context, dbItem *CredentialDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CredDao) Exist(ctx context.Context, projectId, CredentialId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": CredentialId})
	return count > 0, err
}

func (db *_CredDao) Get(ctx context.Context, projectId, CredentialId string) (*CredentialDbItem, error) {
	retItem := &CredentialDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": CredentialId}).Decode(retItem)
	return retItem, err
}

func (db *_CredDao) Remove(ctx context.Context, projectId, CredentialId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"projectId": projectId, "_id": CredentialId})
	return err
}

func (db *_CredDao) List(ctx context.Context, projectId string) ([]*CredentialDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*CredentialDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
