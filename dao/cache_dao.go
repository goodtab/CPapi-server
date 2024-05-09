//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package dao

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

const (
	_CACHE_PREFIX_SESS            = "sess:"
	_CACHE_PREFIX_ADMIN_SESS      = "admSess:"
	_CACHE_PREFIX_NOTICE_KEY      = "nk:"
	_CACHE_PREFIX_AUTH_CODE       = "authcode:"
	_CACHE_PREFIX_AUTH_CODE_TIME  = "authcodetime:"
	_CACHE_PREFIX_CAPTCHA         = "captcha:"
	_CACHE_PREFIX_DOC_EDIT        = "docedit:"
	_CACHE_PREFIX_BOARD_NODE_EDIT = "boardnodeedit:"
	_CACHE_PREFIX_APP_TOKEN       = "apptoken:"
	_CACHE_PREFIX_K8S_TOKEN       = "k8stoken:"
	_CACHE_PREFIX_CICD_RUNNER     = "cicdrunner:"

	CACHE_PREFIX_USER = "user:"
)

type SessionDbItem struct {
	SessionId           string `json:"sessionId"`
	UserId              string `json:"userId"`
	UserName            string `json:"userName"`
	DisplayName         string `json:"displayName"`
	LogoUri             string `json:"logUri"`
	UserType            uint32 `json:"userType"`
	TestAccount         bool   `json:"testAccount"`
	AtomGitAccessToken  string `json:"atomGitAccessToken"`
	AtomGitRefreshToken string `json:"atomGitRefreshToken"`
	AtomGitLastRefresh  int64  `json:"atomGitLastRefresh"`
}

type AdminSessionDbItem struct {
	AdminSessionId string `json:"adminSessionId"`
	UserName       string `json:"userName"`
	ToSignStr      string `json:"toSignStr"`
	AuthOk         bool   `json:"authOk"`
}

type DocEditDbItem struct {
	ProjectId  string `json:"projectId"`
	DocId      string `json:"docId"`
	EditUserId string `json:"editUserId"`
}

type BoardNodeEditDbItem struct {
	ProjectId  string `json:"projectId"`
	BoardId    string `json:"boardId"`
	NodeId     string `json:"nodeId"`
	EditUserId string `json:"editUserId"`
}

type AppTokenDbItem struct {
	AppToken  string `json:"appToken"`
	ProjectId string `json:"projectId"`
	UserId    string `json:"userId"`
}

type K8sTokenDbItem struct {
	K8sToken     string `json:"k8sToken"`
	ProjectId    string `json:"projectId"`
	MemberUserId string `json:"memberUserId"`
	Admin        bool   `json:"admin"`
}

type CiCdRunnerDbItem struct {
	RunnerId      string   `json:"runnerId"`
	RandomStrList []string `json:"randomStrList"`
}

type _CacheDao struct {
	rdb     *redis.Client
	msgChan <-chan *redis.Message
}

func newCacheDao(rdb *redis.Client) (*_CacheDao, error) {
	err := redisotel.InstrumentTracing(rdb)
	if err != nil {
		return nil, err
	}
	err = rdb.ConfigSet(context.Background(), "notify-keyspace-events", "Ex").Err()
	if err != nil {
		return nil, err
	}
	msgChan := rdb.PSubscribe(context.Background(), "__key*__:*").Channel()
	return &_CacheDao{rdb: rdb, msgChan: msgChan}, nil
}

func (db *_CacheDao) GetMsgChan() <-chan *redis.Message {
	return db.msgChan
}

func (db *_CacheDao) SetSession(ctx context.Context, dbItem *SessionDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return err
	}
	db.rdb.SetEx(ctx, CACHE_PREFIX_USER+dbItem.UserId, "{}", 3*time.Minute).Err() //skip error
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_SESS+dbItem.SessionId, data, 15*time.Minute).Err()
}

func (db *_CacheDao) GetSession(ctx context.Context, sessionId string) (*SessionDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_SESS+sessionId).Result()
	if err != nil {
		return nil, false
	}
	retItem := &SessionDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) RemoveSession(ctx context.Context, sessionId string) {
	db.rdb.Del(ctx, _CACHE_PREFIX_SESS+sessionId).Result()
}

func (db *_CacheDao) KeepSessionAlive(ctx context.Context, sessionId string) {
	sessionItem, ok := db.GetSession(ctx, sessionId)
	if ok {
		db.rdb.SetEx(ctx, CACHE_PREFIX_USER+sessionItem.UserId, "{}", 3*time.Minute).Err() //skip error
		db.rdb.Expire(ctx, _CACHE_PREFIX_SESS+sessionId, 15*time.Minute).Result()
	}
}

func (db *_CacheDao) SetAdminSession(ctx context.Context, dbItem *AdminSessionDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return err
	}
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_ADMIN_SESS+dbItem.AdminSessionId, data, 3*time.Minute).Err()
}

func (db *_CacheDao) GetAdminSession(ctx context.Context, adminSessionId string) (*AdminSessionDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_ADMIN_SESS+adminSessionId).Result()
	if err != nil {
		return nil, false
	}
	retItem := &AdminSessionDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) KeepAdminSessionAlive(ctx context.Context, adminSessionId string) {
	_, ok := db.GetAdminSession(ctx, adminSessionId)
	if ok {
		db.rdb.Expire(ctx, _CACHE_PREFIX_ADMIN_SESS+adminSessionId, 3*time.Minute).Result()
	}
}

func (db *_CacheDao) SetNoticeKey(ctx context.Context, channelPath, noticeKey string) error {
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_NOTICE_KEY+channelPath, noticeKey, 7*24*time.Hour).Err()
}

func (db *_CacheDao) GetNoticeKey(ctx context.Context, channelPath string) (string, bool) {
	noticeKey, err := db.rdb.Get(ctx, _CACHE_PREFIX_NOTICE_KEY+channelPath).Result()
	if err != nil {
		return "", false
	}
	return noticeKey, true
}

func (db *_CacheDao) ExistUser(ctx context.Context, userId string) (bool, error) {
	c, err := db.rdb.Exists(ctx, CACHE_PREFIX_USER+userId).Result()
	return c > 0, err
}

func (db *_CacheDao) SetAuthCode(ctx context.Context, userName, authCode string) error {
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_AUTH_CODE+userName, authCode, 300*time.Second).Err()
}

func (db *_CacheDao) GetAuthCode(ctx context.Context, userName string) (string, error) {
	return db.rdb.Get(ctx, _CACHE_PREFIX_AUTH_CODE+userName).Result()
}

func (db *_CacheDao) SetAuthCodeTime(ctx context.Context, userName string, nowTime int64) error {
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_AUTH_CODE_TIME+userName, nowTime, 300*time.Second).Err()
}

func (db *_CacheDao) GetAuthCodeTime(ctx context.Context, userName string) int64 {
	val, err := db.rdb.Get(ctx, _CACHE_PREFIX_AUTH_CODE_TIME+userName).Result()
	if err != nil {
		return 0
	}
	intVal, _ := strconv.ParseInt(val, 10, 64)
	return intVal
}

func (db *_CacheDao) SetCaptcha(ctx context.Context, captchaId, captchaValue string) error {
	return db.rdb.SetNX(ctx, _CACHE_PREFIX_CAPTCHA+captchaId, captchaValue, 60*time.Second).Err()
}

func (db *_CacheDao) GetCaptcha(ctx context.Context, captchaId string) (string, error) {
	return db.rdb.Get(ctx, _CACHE_PREFIX_CAPTCHA+captchaId).Result()
}

func (db *_CacheDao) RemoveCaptcha(ctx context.Context, captchaId string) {
	db.rdb.Del(ctx, _CACHE_PREFIX_CAPTCHA+captchaId)
}

func (db *_CacheDao) SetDocEdit(ctx context.Context, dbItem *DocEditDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return err
	}
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_DOC_EDIT+dbItem.DocId, data, 1*time.Minute).Err()
}

func (db *_CacheDao) ExistDocEdit(ctx context.Context, docId string) (bool, error) {
	c, err := db.rdb.Exists(ctx, _CACHE_PREFIX_DOC_EDIT+docId).Result()
	return c > 0, err
}

func (db *_CacheDao) GetDocEdit(ctx context.Context, docId string) (*DocEditDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_DOC_EDIT+docId).Result()
	if err != nil {
		return nil, false
	}
	retItem := &DocEditDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) KeepDocEdit(ctx context.Context, docId string) {
	ok, _ := db.ExistDocEdit(ctx, docId)
	if ok {
		db.rdb.Expire(ctx, _CACHE_PREFIX_DOC_EDIT+docId, 1*time.Minute).Result()
	}
}

func (db *_CacheDao) RemoveDocEdit(ctx context.Context, docId string) {
	db.rdb.Del(ctx, _CACHE_PREFIX_DOC_EDIT+docId).Result()
}

func (db *_CacheDao) SetAppToken(ctx context.Context, dbItem *AppTokenDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return nil
	}
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_APP_TOKEN+dbItem.AppToken, data, 1*time.Minute).Err()
}

func (db *_CacheDao) GetAppToken(ctx context.Context, appToken string) (*AppTokenDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_APP_TOKEN+appToken).Result()
	if err != nil {
		return nil, false
	}
	retItem := &AppTokenDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) SetK8sToken(ctx context.Context, dbItem *K8sTokenDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return nil
	}
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_K8S_TOKEN+dbItem.K8sToken, data, 1*time.Minute).Err()
}

func (db *_CacheDao) GetK8sToken(ctx context.Context, k8sToken string) (*K8sTokenDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_K8S_TOKEN+k8sToken).Result()
	if err != nil {
		return nil, false
	}
	retItem := &K8sTokenDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) RemoveK8sToken(ctx context.Context, k8sToken string) {
	db.rdb.Del(ctx, _CACHE_PREFIX_K8S_TOKEN+k8sToken).Result()
}

func (db *_CacheDao) SetCiCdRunner(ctx context.Context, dbItem *CiCdRunnerDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return nil
	}
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_CICD_RUNNER+dbItem.RunnerId, data, 10*time.Minute).Err()
}

func (db *_CacheDao) GetCiCdRunner(ctx context.Context, runnerId string) (*CiCdRunnerDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_CICD_RUNNER+runnerId).Result()
	if err != nil {
		return nil, false
	}
	retItem := &CiCdRunnerDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) ExistCiCdRunner(ctx context.Context, runnerId string) (bool, error) {
	c, err := db.rdb.Exists(ctx, _CACHE_PREFIX_CICD_RUNNER+runnerId).Result()
	return c > 0, err
}

func (db *_CacheDao) SetBoardNodeEdit(ctx context.Context, dbItem *BoardNodeEditDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return err
	}
	return db.rdb.SetEx(ctx, _CACHE_PREFIX_BOARD_NODE_EDIT+dbItem.NodeId, data, 1*time.Minute).Err()
}

func (db *_CacheDao) ExistBoardNodeEdit(ctx context.Context, nodeId string) (bool, error) {
	c, err := db.rdb.Exists(ctx, _CACHE_PREFIX_BOARD_NODE_EDIT+nodeId).Result()
	return c > 0, err
}

func (db *_CacheDao) GetBoardNodeEdit(ctx context.Context, nodeId string) (*BoardNodeEditDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_BOARD_NODE_EDIT+nodeId).Result()
	if err != nil {
		return nil, false
	}
	retItem := &BoardNodeEditDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) KeepBoardNodeEdit(ctx context.Context, nodeId string) {
	ok, _ := db.ExistBoardNodeEdit(ctx, nodeId)
	if ok {
		db.rdb.Expire(ctx, _CACHE_PREFIX_BOARD_NODE_EDIT+nodeId, 1*time.Minute).Result()
	}
}

func (db *_CacheDao) RemoveBoardNodeEdit(ctx context.Context, nodeId string) {
	db.rdb.Del(ctx, _CACHE_PREFIX_BOARD_NODE_EDIT+nodeId).Result()
}
