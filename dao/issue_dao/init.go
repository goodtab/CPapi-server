package issue_dao

import "go.mongodb.org/mongo-driver/mongo"

var SpritDao *_SpritDao
var SpritStateDao *_SpritStateDao
var SpritLinkDocDao *_SpritLinkDocDao
var IssueDao *_IssueDao
var RemoveIssueDao *_RemoveIssueDao
var IssueCommentDao *_IssueCommentDao
var SubIssueDao *_SubIssueDao
var DependDao *_DependDao
var BurnDownInfoDao *_BurnDownInfoDao
var WatchSpritInfoDao *_WatchSpritInfoDao
var SummaryItemDao *_SummaryItemDao
var IssueWatchDao *_IssueWatchDao

func InitDao(mgoDb *mongo.Database) (err error) {
	SpritDao, err = newSpritDao(mgoDb)
	if err != nil {
		return
	}
	SpritStateDao, err = newSpritStateDao(mgoDb)
	if err != nil {
		return
	}
	SpritLinkDocDao, err = newSpritLinkDocDao(mgoDb)
	if err != nil {
		return
	}
	IssueDao, err = newIssueDao(mgoDb)
	if err != nil {
		return
	}
	RemoveIssueDao, err = newRemoveIssueDao(mgoDb)
	if err != nil {
		return
	}
	IssueCommentDao, err = newIssueCommentDao(mgoDb)
	if err != nil {
		return
	}
	SubIssueDao, err = newSubIssueDao(mgoDb)
	if err != nil {
		return
	}
	DependDao, err = newDependDao(mgoDb)
	if err != nil {
		return
	}
	BurnDownInfoDao, err = newBurnDownInfoDao(mgoDb)
	if err != nil {
		return
	}
	WatchSpritInfoDao, err = newWatchSpritInfoDao(mgoDb)
	if err != nil {
		return
	}
	SummaryItemDao, err = newSummaryItemDao(mgoDb)
	if err != nil {
		return
	}
	IssueWatchDao, err = newIssueWatchDao(mgoDb)
	if err != nil {
		return
	}
	return
}
