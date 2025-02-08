//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitee_triger

import (
	"fmt"
	"testing"
)

const _PUSH_HOOK_DATA = `
{
  "ref": "refs/heads/test_version",
  "sign": "",
  "user": {
    "id": 1,
    "url": "https://gitee.com/oschina-org",
    "name": "Gitee",
    "email": "gitee@gitee.com",
    "username": "oschina-org",
    "user_name": "oschina-org"
  },
  "after": "ad2f7b1729eea675cd44da48f5e53abdf8f242a8",
  "before": "3a6902040b2fd1e240315a84611d36eef14b4f2f",
  "pusher": {
    "id": 1,
    "url": "https://gitee.com/oschina-org",
    "name": "Gitee",
    "email": "gitee@gitee.com",
    "username": "oschina-org",
    "user_name": "oschina-org"
  },
  "sender": {
    "id": 1,
    "url": "https://gitee.com/oschina-org",
    "name": "Gitee",
    "time": "2020-04-15T21:09:40+08:00",
    "type": "User",
    "email": "gitee@gitee.com",
    "login": "oschina-org",
    "html_url": "https://gitee.com/oschina-org",
    "username": "oschina-org",
    "user_name": "oschina-org",
    "avatar_url": "https://gitee.com/assets/favicon.ico",
    "site_admin": false
  },
  "commits": [
    {
      "id": "3a6902040b2fd1e240315a84611d36eef14b4f2f",
      "url": "https://gitee.com/oschina/gitee/commit/3a6902040b2fd1e240315a84611d36eef14b4f2f",
      "author": {
        "id": 1,
        "url": "https://gitee.com/oschina-org",
        "name": "Gitee",
        "time": "2020-04-15T21:09:40+08:00",
        "email": "gitee@gitee.com",
        "username": "oschina-org",
        "user_name": "oschina-org"
      },
      "message": "这是一条测试 Push 类型 WebHook 触发的推送",
      "tree_id": "ad2f7b1729eea675cd44da48f5e53abdf8f242a8",
      "distinct": true,
      "modified": [
        "README.md"
      ],
      "committer": {
        "id": 1,
        "url": "https://gitee.com/oschina-org",
        "name": "Gitee",
        "email": "gitee@gitee.com",
        "username": "oschina-org",
        "user_name": "oschina-org"
      },
      "timestamp": "2020-04-15T21:09:40+08:00",
      "parent_ids": [
        "ad2f7b1729eea675cd44da48f5e53abdf8f242a8"
      ]
    }
  ],
  "compare": "https://gitee.com/oschina/gitee/compare/3a6902040b2fd1e240315a84611d36eef14b4f2f...ad2f7b1729eea675cd44da48f5e53abdf8f242a8",
  "created": false,
  "deleted": false,
  "hook_id": 1457589,
  "project": {
    "id": 151,
    "url": "https://gitee.com/oschina/git-osc",
    "fork": false,
    "name": "Gitee FeedBack",
    "path": "git-osc",
    "owner": {
      "id": 1,
      "url": "https://gitee.com/oschina-org",
      "name": "Gitee",
      "time": "2020-04-15T21:09:40+08:00",
      "type": "User",
      "email": "gitee@gitee.com",
      "login": "oschina-org",
      "html_url": "https://gitee.com/oschina-org",
      "username": "oschina-org",
      "user_name": "oschina-org",
      "avatar_url": "https://gitee.com/assets/favicon.ico",
      "site_admin": false
    },
    "git_url": "git://gitee.com:oschina/git-osc.git",
    "private": false,
    "ssh_url": "git@gitee.com:oschina/git-osc.git",
    "svn_url": "svn://gitee.com/oschina/git-osc",
    "has_wiki": true,
    "html_url": "https://gitee.com/oschina/git-osc",
    "language": "ruby",
    "clone_url": "https://gitee.com/oschina/git-osc.git",
    "full_name": "oschina/git-osc",
    "has_pages": false,
    "namespace": "oschina",
    "pushed_at": "2020-04-15T21:09:40+08:00",
    "created_at": "2020-04-15T21:09:40+08:00",
    "has_issues": true,
    "updated_at": "2020-04-15T21:09:40+08:00",
    "description": "",
    "forks_count": 0,
    "git_ssh_url": "git@gitee.com:oschina/git-osc.git",
    "git_svn_url": "svn://gitee.com/oschina/git-osc",
    "git_http_url": "https://gitee.com/oschina/git-osc.git",
    "default_branch": "master",
    "watchers_count": 12,
    "stargazers_count": 11,
    "open_issues_count": 0,
    "name_with_namespace": "OSCHINA/git-osc",
    "path_with_namespace": "oschina/git-osc"
  },
  "user_id": 1,
  "hook_url": "http://175.178.105.150:9088/",
  "password": "123123123",
  "hook_name": "push_hooks",
  "user_name": "Gitee",
  "enterprise": {
    "url": "https://gitee.com/oschina",
    "name": "OSCHINA"
  },
  "repository": {
    "id": 151,
    "url": "https://gitee.com/oschina/git-osc",
    "fork": false,
    "name": "Gitee FeedBack",
    "path": "git-osc",
    "owner": {
      "id": 1,
      "url": "https://gitee.com/oschina-org",
      "name": "Gitee",
      "time": "2020-04-15T21:09:40+08:00",
      "type": "User",
      "email": "gitee@gitee.com",
      "login": "oschina-org",
      "html_url": "https://gitee.com/oschina-org",
      "username": "oschina-org",
      "user_name": "oschina-org",
      "avatar_url": "https://gitee.com/assets/favicon.ico",
      "site_admin": false
    },
    "git_url": "git://gitee.com:oschina/git-osc.git",
    "private": false,
    "ssh_url": "git@gitee.com:oschina/git-osc.git",
    "svn_url": "svn://gitee.com/oschina/git-osc",
    "has_wiki": true,
    "html_url": "https://gitee.com/oschina/git-osc",
    "language": "ruby",
    "clone_url": "https://gitee.com/oschina/git-osc.git",
    "full_name": "oschina/git-osc",
    "has_pages": false,
    "namespace": "oschina",
    "pushed_at": "2020-04-15T21:09:40+08:00",
    "created_at": "2020-04-15T21:09:40+08:00",
    "has_issues": true,
    "updated_at": "2020-04-15T21:09:40+08:00",
    "description": "",
    "forks_count": 0,
    "git_ssh_url": "git@gitee.com:oschina/git-osc.git",
    "git_svn_url": "svn://gitee.com/oschina/git-osc",
    "git_http_url": "https://gitee.com/oschina/git-osc.git",
    "default_branch": "master",
    "watchers_count": 12,
    "stargazers_count": 11,
    "open_issues_count": 0,
    "name_with_namespace": "OSCHINA/git-osc",
    "path_with_namespace": "oschina/git-osc"
  },
  "head_commit": {
    "id": "3a6902040b2fd1e240315a84611d36eef14b4f2f",
    "url": "https://gitee.com/oschina/gitee/commit/3a6902040b2fd1e240315a84611d36eef14b4f2f",
    "author": {
      "id": 1,
      "url": "https://gitee.com/oschina-org",
      "name": "Gitee",
      "time": "2020-04-15T21:09:40+08:00",
      "email": "gitee@gitee.com",
      "username": "oschina-org",
      "user_name": "oschina-org"
    },
    "message": "这是一条测试 Push 类型 WebHook 触发的推送",
    "tree_id": "ad2f7b1729eea675cd44da48f5e53abdf8f242a8",
    "distinct": true,
    "modified": [
      "README.md"
    ],
    "committer": {
      "id": 1,
      "url": "https://gitee.com/oschina-org",
      "name": "Gitee",
      "email": "gitee@gitee.com",
      "username": "oschina-org",
      "user_name": "oschina-org"
    },
    "timestamp": "2020-04-15T21:09:40+08:00",
    "parent_ids": [
      "ad2f7b1729eea675cd44da48f5e53abdf8f242a8"
    ]
  },
  "total_commits_count": 1,
  "commits_more_than_ten": false
}
`

func TestExtractPushHookAttr(t *testing.T) {
	attrList, err := ExtractPushHookAttr([]byte(_PUSH_HOOK_DATA))
	if err != nil {
		t.Fatal(err)
		t.FailNow()
	}
	fmt.Println(attrList)
}
