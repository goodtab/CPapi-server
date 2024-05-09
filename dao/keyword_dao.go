//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package dao

import (
	"context"
	"sync"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type _KeywordDbItem struct {
	Value string `bson:"_id"`
}

type _KeywordItem struct {
	head        rune
	keywordList [][]rune
}

type _KeywordDao struct {
	keywordMap      map[rune]*_KeywordItem
	mc              *mongo.Collection
	lock            sync.RWMutex
	notAllowCharMap map[rune]bool
}

func newKeywordDao(db *mongo.Database) (*_KeywordDao, error) {
	mc := db.Collection(db_ns.DB_NS_GLOBAL + "keyword")
	notAllowCharMap := map[rune]bool{}
	for _, c := range "1234567890abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ,.<>?/'\";:`~!@#$%^&*()-_=+[]{}\\|" {
		notAllowCharMap[c] = true
	}
	ret := &_KeywordDao{mc: mc, notAllowCharMap: notAllowCharMap}
	err := ret.loadData(context.Background())
	if err != nil {
		return nil, err
	}
	return ret, nil
}

func (db *_KeywordDao) loadData(ctx context.Context) error {
	cursor, err := db.mc.Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	itemList := []*_KeywordDbItem{}
	err = cursor.All(ctx, &itemList)
	if err != nil {
		return err
	}
	tmpMap := map[rune]*_KeywordItem{}
	for _, item := range itemList {
		if len(item.Value) == 0 {
			continue
		}
		if db.hasNotAllowChar(item.Value) {
			continue
		}
		head := []rune(item.Value)[0]
		cacheItem, ok := tmpMap[head]
		if !ok {
			cacheItem = &_KeywordItem{
				head:        head,
				keywordList: [][]rune{},
			}
		}
		cacheItem.keywordList = append(cacheItem.keywordList, []rune(item.Value))
		tmpMap[head] = cacheItem
	}
	db.lock.Lock()
	defer db.lock.Unlock()
	db.keywordMap = tmpMap
	return nil
}

func (db *_KeywordDao) hasNotAllowChar(kw string) bool {
	for _, c := range kw {
		ok := db.notAllowCharMap[c]
		if ok {
			return true
		}
	}
	return false
}

func (db *_KeywordDao) CheckKeyWrod(ctx context.Context, content string) []string {
	db.lock.RLock()
	defer db.lock.RUnlock()

	retList := []string{}

	contentData := []rune(content)
	contentLen := len(contentData)
	for index, c := range contentData {
		cacheItem, ok := db.keywordMap[c]
		if !ok {
			continue
		}
		for _, cmpValue := range cacheItem.keywordList {
			cmpValueLen := len(cmpValue)
			if index+cmpValueLen > contentLen {
				continue
			}
			match := true
			for i, cmpCahr := range cmpValue {
				if contentData[index+i] != cmpCahr {
					match = false
					break
				}
			}
			if match {
				retList = append(retList, string(cmpValue))
			}
		}
	}
	return retList
}
