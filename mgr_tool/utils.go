package main

import (
	"context"
	"time"

	"github.com/elastic/go-elasticsearch/v7"
	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao"
)

func connMongoDb(dbUrl, dbName string) (*mongo.Database, error) {
	clientOpts := options.Client().ApplyURI(dbUrl).SetConnectTimeout(10 * time.Second)
	client, err := mongo.Connect(context.Background(), clientOpts)
	if err != nil {
		return nil, err
	}
	return client.Database(dbName), nil
}

func initDao() error {
	servCfg, err := config.ReadConfig(serverCfgPath)
	if err != nil {
		return err
	}
	mgoDb, err := connMongoDb(servCfg.DataBase.Mongo.Url, servCfg.DataBase.Mongo.DataBase)
	if err != nil {
		return err
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     servCfg.DataBase.Redis.Addr,
		Password: servCfg.DataBase.Redis.PassWord,
	})
	esClient, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: servCfg.DataBase.Es.Addrs,
		Username:  servCfg.DataBase.Es.UserName,
		Password:  servCfg.DataBase.Es.Password,
	})
	if err != nil {
		return err
	}
	return dao.InitDao(mgoDb, rdb, esClient, nil)
}
