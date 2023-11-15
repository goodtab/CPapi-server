package group_dao

import "go.mongodb.org/mongo-driver/mongo"

var InviteDao *_InviteDao
var GroupInfoDao *_GroupInfoDao
var MemberDao *_MemberDao
var PostDao *_PostDao
var CommentDao *_CommentDao
var PostContentDao *_PostContentDao
var RecommendAuditDao *_RecommendAuditDao
var RecommendDao *_RecommendDao

func InitDao(mgoDb *mongo.Database) (err error) {
	InviteDao, err = newInviteDao(mgoDb)
	if err != nil {
		return
	}
	GroupInfoDao, err = newGroupInfoDao(mgoDb)
	if err != nil {
		return
	}
	MemberDao, err = newMemberDao(mgoDb)
	if err != nil {
		return
	}
	PostDao, err = newPostDao(mgoDb)
	if err != nil {
		return
	}
	CommentDao, err = newCommentDao(mgoDb)
	if err != nil {
		return
	}
	PostContentDao, err = newPostContentDao(mgoDb)
	if err != nil {
		return
	}
	RecommendAuditDao, err = newRecommendAuditDao(mgoDb)
	if err != nil {
		return
	}
	RecommendDao, err = newRecommendDao(mgoDb)
	if err != nil {
		return
	}
	return
}
