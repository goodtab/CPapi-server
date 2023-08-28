package rss_api_serv

import (
	"context"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/rss_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *RssApiImpl) GetRunTimeByCrawler(ctx context.Context, req *rss_api.GetRunTimeByCrawlerRequest) (*rss_api.GetRunTimeByCrawlerResponse, error) {
	emptyList := []uint32{}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.GetRunTimeByCrawlerResponse{
			Code:             rss_api.GetRunTimeByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg:           "时间戳相差一分钟以上",
			RunTimeOfDayList: emptyList,
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.GetRunTimeByCrawlerResponse{
			Code:             rss_api.GetRunTimeByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg:           "爬虫不存在",
			RunTimeOfDayList: emptyList,
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.GetRunTimeByCrawlerResponse{
			Code:             rss_api.GetRunTimeByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg:           "签名错误",
			RunTimeOfDayList: emptyList,
		}, nil
	}

	return &rss_api.GetRunTimeByCrawlerResponse{
		Code:             rss_api.GetRunTimeByCrawlerResponse_CODE_OK,
		RunTimeOfDayList: crawlerItem.RunTimeOfDayList,
	}, nil
}

func (apiImpl *RssApiImpl) ListCateByCrawler(ctx context.Context, req *rss_api.ListCateByCrawlerRequest) (*rss_api.ListCateByCrawlerResponse, error) {
	emptyList := []*rss_api.FeedCate{}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.ListCateByCrawlerResponse{
			Code:     rss_api.ListCateByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg:   "时间戳相差一分钟以上",
			CateList: emptyList,
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.ListCateByCrawlerResponse{
			Code:     rss_api.ListCateByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg:   "爬虫不存在",
			CateList: emptyList,
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.ListCateByCrawlerResponse{
			Code:     rss_api.ListCateByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg:   "签名错误",
			CateList: emptyList,
		}, nil
	}

	cateItemList, err := rss_dao.FeedCateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	cateList := []*rss_api.FeedCate{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToFeedCate())
	}
	return &rss_api.ListCateByCrawlerResponse{
		Code:     rss_api.ListCateByCrawlerResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *RssApiImpl) ListFeedByCrawler(ctx context.Context, req *rss_api.ListFeedByCrawlerRequest) (*rss_api.ListFeedByCrawlerResponse, error) {
	emptyList := []*rss_api.Feed{}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.ListFeedByCrawlerResponse{
			Code:     rss_api.ListFeedByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg:   "时间戳相差一分钟以上",
			FeedList: emptyList,
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.ListFeedByCrawlerResponse{
			Code:     rss_api.ListFeedByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg:   "爬虫不存在",
			FeedList: emptyList,
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.ListFeedByCrawlerResponse{
			Code:     rss_api.ListFeedByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg:   "签名错误",
			FeedList: emptyList,
		}, nil
	}

	feedItemList, err := rss_dao.FeedDao.ListAll(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	feedList := []*rss_api.Feed{}
	for _, feedItem := range feedItemList {
		feedList = append(feedList, feedItem.ToFeed())
	}
	return &rss_api.ListFeedByCrawlerResponse{
		Code:     rss_api.ListFeedByCrawlerResponse_CODE_OK,
		FeedList: feedList,
	}, nil
}

func (apiImpl *RssApiImpl) CheckEntryByCrawler(ctx context.Context, req *rss_api.CheckEntryByCrawlerRequest) (*rss_api.CheckEntryByCrawlerResponse, error) {
	emptyList := []string{}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.CheckEntryByCrawlerResponse{
			Code:            rss_api.CheckEntryByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg:          "时间戳相差一分钟以上",
			NewEntryUrlList: emptyList,
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.CheckEntryByCrawlerResponse{
			Code:            rss_api.CheckEntryByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg:          "爬虫不存在",
			NewEntryUrlList: emptyList,
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.CheckEntryByCrawlerResponse{
			Code:            rss_api.CheckEntryByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg:          "签名错误",
			NewEntryUrlList: emptyList,
		}, nil
	}

	oldUrlList, err := rss_dao.FeedEntryDao.Distinct(ctx, req.EntryUrlList)
	if err != nil {
		return nil, err
	}
	oldUrlMap := map[string]bool{}
	for _, oldUrl := range oldUrlList {
		oldUrlMap[oldUrl] = true
	}

	retList := []string{}
	for _, entryUrl := range req.EntryUrlList {
		if oldUrlMap[entryUrl] {
			continue
		}
		retList = append(retList, entryUrl)
	}
	return &rss_api.CheckEntryByCrawlerResponse{
		Code:            rss_api.CheckEntryByCrawlerResponse_CODE_OK,
		NewEntryUrlList: retList,
	}, nil
}

func (apiImpl *RssApiImpl) AddCateByCrawler(ctx context.Context, req *rss_api.AddCateByCrawlerRequest) (*rss_api.AddCateByCrawlerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.AddCateByCrawlerResponse{
			Code:   rss_api.AddCateByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.AddCateByCrawlerResponse{
			Code:   rss_api.AddCateByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg: "爬虫不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.AddCateByCrawlerResponse{
			Code:   rss_api.AddCateByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err := rss_dao.FeedCateDao.Exist(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		if exist {
			err = rss_dao.FeedCateDao.Update(sessCtx, req.CateId, req.CateName, req.OrderIndex)
			if err != nil {
				return nil, err
			}
		} else {
			err = rss_dao.FeedCateDao.Insert(sessCtx, &rss_dao.FeedCateDbItem{
				CateId:     req.CateId,
				CateName:   req.CateName,
				FeedCount:  0,
				OrderIndex: req.OrderIndex,
			})
			if err != nil {
				return nil, err
			}
		}
		return &rss_api.AddCateByCrawlerResponse{
			Code: rss_api.AddCateByCrawlerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AddCateByCrawlerResponse), nil
}

func (apiImpl *RssApiImpl) AddFeedByCrawler(ctx context.Context, req *rss_api.AddFeedByCrawlerRequest) (*rss_api.AddFeedByCrawlerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.AddFeedByCrawlerResponse{
			Code:   rss_api.AddFeedByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.AddFeedByCrawlerResponse{
			Code:   rss_api.AddFeedByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg: "爬虫不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.AddFeedByCrawlerResponse{
			Code:   rss_api.AddFeedByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	exist, err := rss_dao.FeedCateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &rss_api.AddFeedByCrawlerResponse{
			Code:   rss_api.AddFeedByCrawlerResponse_CODE_NO_CATE,
			ErrMsg: "目标分类不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err = rss_dao.FeedDao.Exist(sessCtx, req.FeedId)
		if err != nil {
			return nil, err
		}
		if exist {
			err = rss_dao.FeedDao.Update(sessCtx, req.FeedId, req.FeedName, req.CateId, req.RootUrl, req.TagList)
			if err != nil {
				return nil, err
			}
		} else {
			err = rss_dao.FeedDao.Insert(sessCtx, &rss_dao.FeedDbItem{
				FeedId:        req.FeedId,
				FeedName:      req.FeedName,
				CateId:        req.CateId,
				RootUrl:       req.RootUrl,
				EntryCount:    0,
				WatchCount:    0,
				LastTimeStamp: time.Now().UnixNano() / 1e6,
				TagList:       req.TagList,
			})
			if err != nil {
				return nil, err
			}
			count, err := rss_dao.FeedDao.Count(sessCtx, req.CateId)
			if err != nil {
				return nil, err
			}
			err = rss_dao.FeedCateDao.UpdateFeedCount(sessCtx, req.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &rss_api.AddFeedByCrawlerResponse{
			Code: rss_api.AddFeedByCrawlerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AddFeedByCrawlerResponse), nil
}

func (apiImpl *RssApiImpl) AddEntryByCrawler(ctx context.Context, req *rss_api.AddEntryByCrawlerRequest) (*rss_api.AddEntryByCrawlerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &rss_api.AddEntryByCrawlerResponse{
			Code:   rss_api.AddEntryByCrawlerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检测爬虫是否存在
	crawlerItem, err := rss_dao.CrawlerDao.Get(ctx, req.CrawlerId)
	if err != nil {
		return &rss_api.AddEntryByCrawlerResponse{
			Code:   rss_api.AddEntryByCrawlerResponse_CODE_NO_CRAWLER,
			ErrMsg: "爬虫不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenCrawlerSign(req.RandomStr, crawlerItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &rss_api.AddEntryByCrawlerResponse{
			Code:   rss_api.AddEntryByCrawlerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	exist, err := rss_dao.FeedDao.Exist(ctx, req.FeedId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &rss_api.AddEntryByCrawlerResponse{
			Code:   rss_api.AddEntryByCrawlerResponse_CODE_NO_FEED,
			ErrMsg: "目标不存在",
		}, nil
	}

	exist, err = rss_dao.FeedEntryDao.Exist(ctx, req.EntryUrl)
	if err != nil {
		return nil, err
	}
	if exist {
		return &rss_api.AddEntryByCrawlerResponse{
			Code:   rss_api.AddEntryByCrawlerResponse_CODE_ENTRY_EXIST,
			ErrMsg: "记录已存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = rss_dao.FeedEntryDao.Insert(sessCtx, &rss_dao.FeedEntryDbItem{
			EntryUrl:  req.EntryUrl,
			FeedId:    req.FeedId,
			Title:     req.Title,
			ImgFileId: req.ImgFileId,
			Summary:   req.Summary,
			TimeStamp: req.TimeStamp,
		})
		if err != nil {
			return nil, err
		}
		count, err := rss_dao.FeedEntryDao.Count(sessCtx, []string{req.FeedId})
		if err != nil {
			return nil, err
		}
		err = rss_dao.FeedDao.UpdateEntryCount(sessCtx, req.FeedId, count, req.TimeStamp)
		if err != nil {
			return nil, err
		}
		return &rss_api.AddEntryByCrawlerResponse{
			Code: rss_api.AddEntryByCrawlerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*rss_api.AddEntryByCrawlerResponse), nil
}
