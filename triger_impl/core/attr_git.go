//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package core

//Git相关的webhook属性

const (
	GIT_HOOK_TYPE = "git.hookType"
	GIT_NAME      = "git.name"
	GIT_WEB_URL   = "git.webUrl"
	GIT_HTTP_URL  = "git.httpUrl"
	GIT_SSH_URL   = "git.sshUrl"
	GIT_USERNAME  = "git.username"

	//tag hook相关属性
	GIT_TAG_BEFORE   = "git.tag.before"
	GIT_TAG_AFTER    = "git.tag.after"
	GIT_TAG_REF      = "git.tag.ref"
	GIT_TAG_BASE_REF = "git.tag.baseRef"

	//push hook相关属性
	GIT_PUSH_BEFORE = "git.push.before"
	GIT_PUSH_AFTER  = "git.push.after"
	GIT_PUSH_REF    = "git.push.ref"

	//issue hook相关属性
	GIT_ISSUE_CREATE_AT = "git.issue.createAt"
	GIT_ISSUE_UPDATE_AT = "git.issue.updateAt"
	GIT_ISSUE_TITLE     = "git.issue.title"
	GIT_ISSUE_ACTION    = "git.issue.action"
	GIT_ISSUE_STATE     = "git.issue.state"
)
