package pub_search_dao

import "go.mongodb.org/mongo-driver/mongo"

var SiteCateDao *_SiteCateDao
var SiteDao *_SiteDao
var UserSiteDao *_UserSiteDao

func InitDao(mgoDb *mongo.Database) (err error) {
	SiteCateDao, err = newSiteCateDao(mgoDb)
	if err != nil {
		return
	}
	SiteDao, err = newSiteDao(mgoDb)
	if err != nil {
		return
	}
	UserSiteDao, err = newUserSiteDao(mgoDb)
	if err != nil {
		return
	}
	return
}
