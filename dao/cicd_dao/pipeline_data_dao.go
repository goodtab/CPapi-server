package cicd_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type PositionDbItem struct {
	X int32 `bson:"x"`
	Y int32 `bson:"y"`
}

type GitsourceJobDbItem struct {
	JobId        string         `bson:"jobId"`
	CredentialId string         `bson:"credentialId"`
	GitUrl       string         `bson:"gitUrl"`
	Position     PositionDbItem `bson:"position"`
	Timeout      uint32         `bson:"timeout"`
}

type DockerJobDbItem struct {
	ImageUrl          string `bson:"imageUrl"`
	ScriptContent     string `bson:"scriptContent"`
	SrcDataVol        string `bson:"srcDataVol"`
	SharedDataVol     string `bson:"sharedDataVol"`
	PersistentDataVol string `bson:"persistentDataVol"`
}

type ShellJobDbItem struct {
	ShellType     uint32 `bson:"shellType"`
	ScriptContent string `bson:"scriptContent"`
}

type ServiceJobDbItem struct {
	DockerComposeFileId   string `bson:"dockerComposeFileId"`
	DockerComposeFileName string `bson:"dockerComposeFileName"`
}

type ExecEnvDbItem struct {
	EnvId string `bson:"envId"`
	Name  string `bson:"name"`
	Value string `bson:"value"`
}

type ExecJobDbItem struct {
	JobId          string            `bson:"jobId"`
	JobName        string            `bson:"jobName"`
	JobType        uint32            `bson:"jobType"`
	DependJobList  []string          `bson:"dependJobList"`
	RunOnParamList []string          `bson:"runOnParamList"`
	Position       PositionDbItem    `bson:"position"`
	Timeout        uint32            `bson:"timeout"`
	EnvList        []ExecEnvDbItem   `bson:"envList"`
	DockerJob      *DockerJobDbItem  `bson:"dockerJob"`
	ShellJob       *ShellJobDbItem   `bson:"shellJob"`
	ServiceJob     *ServiceJobDbItem `bson:"serviceJob"`
}

type PipeLineDbItem struct {
	DataId       string             `bson:"_id"`
	PipeLineId   string             `bson:"pipeLineId"`
	GitsourceJob GitsourceJobDbItem `bson:"gitsourceJob"`
	ExecJobList  []ExecJobDbItem    `bson:"execJobList"`
	UpdateUserId string             `bson:"updateUserId"`
	UpdateTime   int64              `bson:"updateTime"`
	ExecCount    uint32             `bson:"execCount"`
}

func (item *PipeLineDbItem) ToPipeLine(indexItem *PipeLineIndexDbItem) *project_cicd_api.PipeLine {
	ret := &project_cicd_api.PipeLine{
		PipeLineId:   item.PipeLineId,
		PipeLineName: indexItem.PipeLineName,
		PlatForm:     project_cicd_api.PLATFORM_TYPE(indexItem.PlatForm),
		GitsourceJob: &project_cicd_api.GitsourceJob{
			JobId:        item.GitsourceJob.JobId,
			CredentialId: item.GitsourceJob.CredentialId,
			GitUrl:       item.GitsourceJob.GitUrl,
			Position: &project_cicd_api.Position{
				X: item.GitsourceJob.Position.X,
				Y: item.GitsourceJob.Position.Y,
			},
			Timeout: item.GitsourceJob.Timeout,
		},
		ExecJobList:  []*project_cicd_api.ExecJob{},
		CreateUserId: indexItem.CreateUserId,
		CreateTime:   indexItem.CreateTime,
		UpdateUserId: item.UpdateUserId,
		UpdateTime:   item.UpdateTime,
		PipeLinePerm: &project_cicd_api.PipeLinePerm{
			UpdateForAll:          indexItem.PipeLinePerm.UpdateForAll,
			ExtraUpdateUserIdList: indexItem.PipeLinePerm.ExtraUpdateUserIdList,
			ExecForAll:            indexItem.PipeLinePerm.ExecForAll,
			ExtraExecUserIdList:   indexItem.PipeLinePerm.ExtraExecUserIdList,
		},
		WatchUserList: []*project_cicd_api.WatchUser{},
		ExecCount:     item.ExecCount,
	}
	for _, jobItem := range item.ExecJobList {
		envList := []*project_cicd_api.ExecEnv{}
		for _, envItem := range jobItem.EnvList {
			envList = append(envList, &project_cicd_api.ExecEnv{
				EnvId: envItem.EnvId,
				Name:  envItem.Name,
				Value: envItem.Value,
			})
		}
		job := &project_cicd_api.ExecJob{
			JobId:          jobItem.JobId,
			JobName:        jobItem.JobName,
			JobType:        project_cicd_api.JOB_TYPE(jobItem.JobType),
			DependJobList:  jobItem.DependJobList,
			RunOnParamList: jobItem.RunOnParamList,
			EnvList:        envList,
			Position: &project_cicd_api.Position{
				X: jobItem.Position.X,
				Y: jobItem.Position.Y,
			},
			Timeout: jobItem.Timeout,
		}
		if jobItem.JobType == uint32(project_cicd_api.JOB_TYPE_JOB_TYPE_DOCKER) {
			job.Job = &project_cicd_api.ExecJob_DockerJob{
				DockerJob: &project_cicd_api.DockerJob{
					ImageUrl:          jobItem.DockerJob.ImageUrl,
					ScriptContent:     jobItem.DockerJob.ScriptContent,
					SrcDataVol:        jobItem.DockerJob.SrcDataVol,
					SharedDataVol:     jobItem.DockerJob.SharedDataVol,
					PersistentDataVol: jobItem.DockerJob.PersistentDataVol,
				},
			}
		} else if jobItem.JobType == uint32(project_cicd_api.JOB_TYPE_JOB_TYPE_SHELL) {
			job.Job = &project_cicd_api.ExecJob_ShellJob{
				ShellJob: &project_cicd_api.ShellJob{
					ShellType:     project_cicd_api.SHELL_TYPE(jobItem.ShellJob.ShellType),
					ScriptContent: jobItem.ShellJob.ScriptContent,
				},
			}
		} else if jobItem.JobType == uint32(project_cicd_api.JOB_TYPE_JOB_TYPE_SERVICE) {
			job.Job = &project_cicd_api.ExecJob_ServiceJob{
				ServiceJob: &project_cicd_api.ServiceJob{
					DockerComposeFileId:   jobItem.ServiceJob.DockerComposeFileId,
					DockerComposeFileName: jobItem.ServiceJob.DockerComposeFileName,
				},
			}
		}
		ret.ExecJobList = append(ret.ExecJobList, job)
	}
	return ret
}

type PipeLineIdWithTime struct {
	PipeLineId string
	UpdateTime int64
}

type _PipeLineDataDao struct {
	mc *mongo.Collection
}

func newPipeLineDataDao(db *mongo.Database) (*_PipeLineDataDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "pipeline_data")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"pipeLineId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_PipeLineDataDao{mc: mc}, nil
}

func (db *_PipeLineDataDao) Insert(ctx context.Context, dbItem *PipeLineDbItem) error {
	dbItem.DataId = db.genDataId(dbItem.PipeLineId, dbItem.UpdateTime)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_PipeLineDataDao) genDataId(pipeLineId string, updateTime int64) string {
	return fmt.Sprintf("%s:%d", pipeLineId, updateTime)
}

func (db *_PipeLineDataDao) Exist(ctx context.Context, idWithTime *PipeLineIdWithTime) (bool, error) {
	dataId := db.genDataId(idWithTime.PipeLineId, idWithTime.UpdateTime)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": dataId, "pipeLineId": idWithTime.PipeLineId})
	return count > 0, err
}

func (db *_PipeLineDataDao) Get(ctx context.Context, idWithTime *PipeLineIdWithTime) (*PipeLineDbItem, error) {
	dataId := db.genDataId(idWithTime.PipeLineId, idWithTime.UpdateTime)
	retItem := &PipeLineDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": dataId, "pipeLineId": idWithTime.PipeLineId}).Decode(retItem)
	return retItem, err
}

func (db *_PipeLineDataDao) ListById(ctx context.Context, idWithTimeList []*PipeLineIdWithTime) ([]*PipeLineDbItem, error) {
	dataIdList := []string{}
	for _, idWithTime := range idWithTimeList {
		dataIdList = append(dataIdList, db.genDataId(idWithTime.PipeLineId, idWithTime.UpdateTime))
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": dataIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*PipeLineDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PipeLineDataDao) RemoveByPipeLine(ctx context.Context, pipeLineId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"pipeLineId": pipeLineId})
	return err
}

func (db *_PipeLineDataDao) RemoveNoExec(ctx context.Context, idWithTime *PipeLineIdWithTime) error {
	dataId := db.genDataId(idWithTime.PipeLineId, idWithTime.UpdateTime)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": dataId, "pipeLineId": idWithTime.PipeLineId, "execCount": 0})
	return err
}

func (db *_PipeLineDataDao) IncExecCount(ctx context.Context, idWithTime *PipeLineIdWithTime) error {
	dataId := db.genDataId(idWithTime.PipeLineId, idWithTime.UpdateTime)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dataId, "pipeLineId": idWithTime.PipeLineId}, bson.M{"$inc": bson.M{"execCount": 1}})
	return err
}
