package project_dao

import "go.mongodb.org/mongo-driver/mongo"

var ProjectInfoDao *_ProjectInfoDao
var MemberInfoDao *_MemberInfoDao
var MemberRoleDao *_MemberRoleDao
var MemberStateDao *_MemberStateDao
var ProjectCounterDao *_ProjectCounterDao
var ProjectInviteDao *_ProjectInviteDao
var LocalTokenDao *_LocalTokenDao
var LocalPermDao *_LocalPermDao
var GoalInfoDao *_GoalInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ProjectInfoDao, err = newProjectInfoDao(mgoDb)
	if err != nil {
		return
	}
	MemberInfoDao, err = newMemberInfoDao(mgoDb)
	if err != nil {
		return
	}
	MemberRoleDao, err = newMemberRoleDao(mgoDb)
	if err != nil {
		return
	}
	MemberStateDao, err = newMemberStateDao(mgoDb)
	if err != nil {
		return
	}
	ProjectCounterDao, err = newProjectCounterDao(mgoDb)
	if err != nil {
		return
	}
	ProjectInviteDao, err = newProjectInviteDao(mgoDb)
	if err != nil {
		return
	}
	LocalTokenDao, err = newLocalTokenDao(mgoDb)
	if err != nil {
		return
	}
	LocalPermDao, err = newLocalPermDao(mgoDb)
	if err != nil {
		return
	}
	GoalInfoDao, err = newGoalInfoDao(mgoDb)
	if err != nil {
		return
	}
	return
}
