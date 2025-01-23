//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package core

import "atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"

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
	GIT_ISSUE_URL       = "git.issue.url"

	//note hook相关属性
	GIT_NOTE_CREATE_AT = "git.note.createAt"
	GIT_NOTE_UPDATE_AT = "git.note.updateAt"
	GIT_NOTE_TITLE     = "git.note.title"
	GIT_NOTE_URL       = "git.note.url"
)

var GitAttrDescList []*project_triger_api.AttrDesc

func init() {
	GitAttrDescList = []*project_triger_api.AttrDesc{
		{
			AttrKey: COMMON_TRIGER_TYPE,
			Desc:    "触发器类型",
			Common:  true,
		},
		{
			AttrKey: COMMON_TRIGER_ID,
			Desc:    "触发器ID",
			Common:  true,
		},
		{
			AttrKey: COMMON_TRIGER_TIME_AT,
			Desc:    "触发时间",
			Common:  true,
		},
		//git通用属性
		{
			AttrKey: GIT_HOOK_TYPE,
			Desc:    "Git WebHook类型",
			Common:  true,
		},
		{
			AttrKey: GIT_NAME,
			Desc:    "仓库名称",
			Common:  true,
		},
		{
			AttrKey: GIT_WEB_URL,
			Desc:    "仓库网站地址",
			Common:  true,
		},
		{
			AttrKey: GIT_HTTP_URL,
			Desc:    "Git Clone https地址",
			Common:  true,
		},
		{
			AttrKey: GIT_SSH_URL,
			Desc:    "Git Clone ssh地址",
			Common:  true,
		},
		{
			AttrKey: GIT_USERNAME,
			Desc:    "触发的用户名",
			Common:  true,
		},
		//tag hook相关
		{
			AttrKey: GIT_TAG_BEFORE,
			Desc:    "标记变更前的sha",
		},
		{
			AttrKey: GIT_TAG_AFTER,
			Desc:    "标记变更后的sha",
		},
		{
			AttrKey: GIT_TAG_REF,
			Desc:    "标记名称",
		},
		{
			AttrKey: GIT_TAG_BASE_REF,
			Desc:    "打标记的分支名",
		},
		//push hook相关
		{
			AttrKey: GIT_PUSH_BEFORE,
			Desc:    "Push前的sha",
		},
		{
			AttrKey: GIT_PUSH_AFTER,
			Desc:    "Push后的sha",
		},
		{
			AttrKey: GIT_PUSH_REF,
			Desc:    "Push的分支",
		},
		//issue hook相关
		{
			AttrKey: GIT_ISSUE_CREATE_AT,
			Desc:    "Issue创建时间",
		},
		{
			AttrKey: GIT_ISSUE_UPDATE_AT,
			Desc:    "Issue更新时间",
		},
		{
			AttrKey: GIT_ISSUE_TITLE,
			Desc:    "Issue标题",
		},
		{
			AttrKey: GIT_ISSUE_ACTION,
			Desc:    "对Issue的操作",
		},
		{
			AttrKey: GIT_ISSUE_STATE,
			Desc:    "Issue的状态",
		},
		{
			AttrKey: GIT_ISSUE_URL,
			Desc:    "Issue的web地址",
		},
		//note hook相关
		{
			AttrKey: GIT_NOTE_CREATE_AT,
			Desc:    "评论的创建时间",
		},
		{
			AttrKey: GIT_NOTE_UPDATE_AT,
			Desc:    "评论的更新时间",
		},
		{
			AttrKey: GIT_NOTE_TITLE,
			Desc:    "评论的标题",
		},
		{
			AttrKey: GIT_NOTE_URL,
			Desc:    "评论的web地址",
		},
	}
}
