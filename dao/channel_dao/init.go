package channel_dao

import "go.mongodb.org/mongo-driver/mongo"

var ChannelInfoDao *_ChannelInfoDao
var RemoveChannelInfoDao *_RemoveChannelInfoDao
var ChannelStateDao *_ChannelStateDao
var ChannelMemberInfoDao *_ChannelMemberInfoDao
var MsgDao *_MsgDao
var ReplyMsgDao *_ReplyMsgDao
var WatchInfoDao *_WatchInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ChannelInfoDao, err = newChannelInfoDao(mgoDb)
	if err != nil {
		return
	}
	RemoveChannelInfoDao, err = newRemoveChannelInfoDao(mgoDb)
	if err != nil {
		return
	}
	ChannelStateDao, err = newChannelStateDao(mgoDb)
	if err != nil {
		return
	}
	ChannelMemberInfoDao, err = newChannelMemberInfoDao(mgoDb)
	if err != nil {
		return
	}
	MsgDao, err = newMsgDao(mgoDb)
	if err != nil {
		return
	}
	ReplyMsgDao, err = newReplyMsgDao(mgoDb)
	if err != nil {
		return
	}
	WatchInfoDao, err = newWatchInfoDao((mgoDb))
	if err != nil {
		return
	}
	return
}
