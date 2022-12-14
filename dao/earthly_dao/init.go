package earthly_dao

import "go.mongodb.org/mongo-driver/mongo"

var RepoInfoDao *_RepoInfoDao
var RobotLinkDao *_RobotLinkDao
var ActionDao *_ActionDao
var ExecInfoDao *_ExecInfoDao
var WatchDao *_WatchDao
var ExecDataDao *_ExecDataDao
var ArtifactDao *_ArtifactDao

func InitDao(mgoDb *mongo.Database) (err error) {
	RepoInfoDao, err = newRepoInfoDao(mgoDb)
	if err != nil {
		return err
	}
	RobotLinkDao, err = newRobotLinkDao(mgoDb)
	if err != nil {
		return err
	}
	ActionDao, err = newActionDao(mgoDb)
	if err != nil {
		return err
	}
	ExecInfoDao, err = newExecInfoDao(mgoDb)
	if err != nil {
		return err
	}
	WatchDao, err = newWatchDao(mgoDb)
	if err != nil {
		return err
	}
	ExecDataDao, err = newExecDataDao(mgoDb)
	if err != nil {
		return err
	}
	ArtifactDao, err = newArtifactDao(mgoDb)
	if err != nil {
		return err
	}
	return nil
}
