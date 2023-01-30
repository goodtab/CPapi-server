package dao

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"jihulab.com/linksaas/proto-gen-go/robot_metric_api"
)

const (
	_CACHE_PREFIX_SESS           = "sess:"
	_CACHE_PREFIX_ADMIN_SESS     = "admSess:"
	_CACHE_PREFIX_NOTICE_KEY     = "nk:"
	_CACHE_PREFIX_AUTH_CODE      = "authcode:"
	_CACHE_PREFIX_AUTH_CODE_TIME = "authcodetime:"
	_CACHE_PREFIX_CAPTCHA        = "captcha:"
	_CACHE_PREFIX_DOC_EDIT       = "docedit:"
	_CACHE_PREFIX_APP_TOKEN      = "apptoken:"
	_CACHE_PREFIX_ROBOT          = "robot:"
	_CACHE_PREFIX_ROBOT_METRIC   = "robotmetric:"
	_CACHE_PREFIX_ARTIFACT_TOKEN = "artifacttoken:"

	CACHE_PREFIX_USER = "user:"
)

type SessionDbItem struct {
	SessionId   string `json:"sessionId"`
	UserId      string `json:"userId"`
	UserName    string `json:"userName"`
	DisplayName string `json:"displayName"`
	LogoUri     string `json:"logUri"`
}

type AdminSessionDbItem struct {
	AdminSessionId string `json:"adminSessionId"`
	UserName       string `json:"userName"`
	ToSignStr      string `json:"toSignStr"`
	AuthOk         bool   `json:"authOk"`
}

type DocEditDbItem struct {
	ProjectId  string `json:"projectId"`
	DocSpaceId string `json:"docSpaceId"`
	DocId      string `json:"docId"`
	EditUserId string `json:"editUserId"`
}

type AppTokenDbItem struct {
	AppToken  string `json:"appToken"`
	ProjectId string `json:"projectId"`
	UserId    string `json:"userId"`
}

type RobotDbItem struct {
	RobotId       string   `json:"robotId"`
	RandomStrList []string `json:"randomStrList"`
}

type ArtiFactContext struct {
	ExecId       string `json:"execId"`
	FsId         string `json:"fsId"`
	MemberUserId string `json:"memberUserId"`
}

type _CacheDao struct {
	rdb     *redis.Client
	msgChan <-chan *redis.Message
}

func newCacheDao(rdb *redis.Client) (*_CacheDao, error) {
	err := rdb.ConfigSet(context.Background(), "notify-keyspace-events", "Ex").Err()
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
	db.rdb.SetEX(ctx, CACHE_PREFIX_USER+dbItem.UserId, "{}", 3*time.Minute).Err() //skip error
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_SESS+dbItem.SessionId, data, 3*time.Minute).Err()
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
		db.rdb.SetEX(ctx, CACHE_PREFIX_USER+sessionItem.UserId, "{}", 3*time.Minute).Err() //skip error
		db.rdb.Expire(ctx, _CACHE_PREFIX_SESS+sessionId, 3*time.Minute).Result()
	}
}

func (db *_CacheDao) SetAdminSession(ctx context.Context, dbItem *AdminSessionDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return err
	}
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_ADMIN_SESS+dbItem.AdminSessionId, data, 10*time.Minute).Err()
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

func (db *_CacheDao) RemoveAdminSession(ctx context.Context, adminSessionId string) {
	db.rdb.Del(ctx, _CACHE_PREFIX_ADMIN_SESS+adminSessionId).Result()
}

func (db *_CacheDao) KeepAdminSessionAlive(ctx context.Context, adminSessionId string) {
	_, ok := db.GetSession(ctx, adminSessionId)
	if ok {
		db.rdb.Expire(ctx, _CACHE_PREFIX_ADMIN_SESS+adminSessionId, 10*time.Minute).Result()
	}
}

func (db *_CacheDao) SetNoticeKey(ctx context.Context, channelPath, noticeKey string) error {
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_NOTICE_KEY+channelPath, noticeKey, 7*24*time.Hour).Err()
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
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_AUTH_CODE+userName, authCode, 300*time.Second).Err()
}

func (db *_CacheDao) GetAuthCode(ctx context.Context, userName string) (string, error) {
	return db.rdb.Get(ctx, _CACHE_PREFIX_AUTH_CODE+userName).Result()
}

func (db *_CacheDao) SetAuthCodeTime(ctx context.Context, userName string, nowTime int64) error {
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_AUTH_CODE_TIME+userName, nowTime, 300*time.Second).Err()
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
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_DOC_EDIT+dbItem.DocId, data, 1*time.Minute).Err()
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
		db.rdb.Expire(ctx, _CACHE_PREFIX_DOC_EDIT+docId, 1*time.Minute)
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
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_APP_TOKEN+dbItem.AppToken, data, 1*time.Minute).Err()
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

func (db *_CacheDao) SetRobot(ctx context.Context, dbItem *RobotDbItem) error {
	data, err := json.Marshal(dbItem)
	if err != nil {
		return nil
	}
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_ROBOT+dbItem.RobotId, data, 3*time.Minute).Err()
}

func (db *_CacheDao) GetRobot(ctx context.Context, robotId string) (*RobotDbItem, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_ROBOT+robotId).Result()
	if err != nil {
		return nil, false
	}
	retItem := &RobotDbItem{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) ExistRobot(ctx context.Context, robotId string) (bool, error) {
	c, err := db.rdb.Exists(ctx, _CACHE_PREFIX_ROBOT+robotId).Result()
	return c > 0, err
}

func (db *_CacheDao) genMetricDataKey(robotId, memberUserId, metricId, label, reqId string) string {
	return _CACHE_PREFIX_ROBOT_METRIC + robotId + memberUserId + metricId + label + reqId
}

func (db *_CacheDao) SetMetricData(ctx context.Context, robotId, memberUserId, reqId string, dataItem *robot_metric_api.MetricData) error {
	data, err := json.Marshal(dataItem)
	if err != nil {
		return nil
	}
	key := db.genMetricDataKey(robotId, memberUserId, dataItem.MetricId, dataItem.Label, reqId)

	return db.rdb.SetEX(ctx, key, data, 10*time.Second).Err()
}

func (db *_CacheDao) GetMetricData(ctx context.Context, robotId, memberUserId, metricId, label, reqId string) (*robot_metric_api.MetricData, bool) {
	key := db.genMetricDataKey(robotId, memberUserId, metricId, label, reqId)

	data, err := db.rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, false
	}
	retItem := &robot_metric_api.MetricData{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}

func (db *_CacheDao) ExistArtifactToken(ctx context.Context, token string) (bool, error) {
	c, err := db.rdb.Exists(ctx, _CACHE_PREFIX_ARTIFACT_TOKEN+token).Result()
	return c > 0, err
}

func (db *_CacheDao) SetArtifactToken(ctx context.Context, token string, artifactCtx *ArtiFactContext) error {
	data, err := json.Marshal(artifactCtx)
	if err != nil {
		return nil
	}
	return db.rdb.SetEX(ctx, _CACHE_PREFIX_ARTIFACT_TOKEN+token, data, 1*time.Hour).Err()
}

func (db *_CacheDao) GetArtifactToken(ctx context.Context, token string) (*ArtiFactContext, bool) {
	data, err := db.rdb.Get(ctx, _CACHE_PREFIX_ARTIFACT_TOKEN+token).Result()
	if err != nil {
		return nil, false
	}
	retItem := &ArtiFactContext{}
	err = json.Unmarshal([]byte(data), retItem)
	if err != nil {
		return nil, false
	}
	return retItem, true
}
