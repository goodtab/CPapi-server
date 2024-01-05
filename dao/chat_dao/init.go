package chat_dao

import "go.mongodb.org/mongo-driver/mongo"

var GroupDao *_GroupDao
var GroupMemberDao *_GroupMemberDao
var GroupMsgIndexDao *_GroupMsgIndexDao

func InitDao(mgoDb *mongo.Database) (err error) {
	GroupDao, err = newGroupDao(mgoDb)
	if err != nil {
		return
	}
	GroupMemberDao, err = newGroupMemberDao(mgoDb)
	if err != nil {
		return
	}
	GroupMsgIndexDao, err = newGroupMsgIndexDao(mgoDb)
	if err != nil {
		return
	}
	return
}
