package project_watch_api_serv

import (
	"jihulab.com/linksaas/proto-gen-go/project_comment_api"
	"jihulab.com/linksaas/proto-gen-go/project_watch_api"
)

func convertTargetType(targetType project_watch_api.WATCH_TARGET_TYPE) project_comment_api.COMMENT_TARGET_TYPE {
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY
	}
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_REQUIRE_MENT {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_REQUIRE_MENT
	}
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_TASK {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_TASK
	}
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_BUG {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_BUG
	}
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_CI_CD {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_CI_CD
	}
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_API_COLL {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_API_COLL
	}
	if targetType == project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_DATA_ANNO {
		return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_DATA_ANNO
	}
	return project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY
}
