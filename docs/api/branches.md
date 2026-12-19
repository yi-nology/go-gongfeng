# 项目分支管理

分支

如果使用 NAMESPACE_PATH/PROJECT_PATH，确保NAMESPACE_PATH/PROJECT_PATH URL编码过，例子： /api/v3/projects/diaspora%2Fdiaspora (/编码 %2F)

### 创建项目分支

在项目里面创建分支


```
POST /api/v3/projects/:id/repository/branches
```


**参数:**



| 参数            | 类型                 | 描述                                        |
| ------------- | ------------------ | ----------------------------------------- |
| id            | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch_name   | string             | 分支名                                       |
| ref           | string             | 从 提交的SHA 或存在的分支 创建新分支                     |


**返回值:**


```json
{
  "name": "123456",
  "protected": false,
  "developers_can_push": false,
  "developers_can_merge": false,
  "commit": {
    "id": "6269835cafdd2356d8b8d4a4e3738c79206c1d06",
    "message": "test",
    "parent_ids": [
      "12345fa022906668338166ce7f2e7bf35d502285"
    ],
    "authored_date": "2012-02-01T06:18:54+0000",
    "author_name": "git_user2",
    "author_email": "git_user2@tencent.com",
    "committed_date": "2012-02-01T06:18:54+0000",
    "committer_name": "git_user2",
    "committer_email": "git_user2@tencent.com",
    "title": "test",
    "created_at": "2012-02-01T06:18:54+0000"
    "short_id": "6269835c"
  }
}
```

### 删除分支

删除项目版本库分支


```
DELETE /api/v3/projects/:id/repository/branches/:branch
```


**参数:**



| 参数       | 类型                 | 描述                                        |
| -------- | ------------------ | ----------------------------------------- |
| id       | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch   | string             | 分支 名                                      |


**返回值:**


```json
{
  "branch_name": "fenzhi01"
}
```

### 分支列表

返回项目版本库 分支 列表，按字母顺序排序


```
GET /api/v3/projects/:id/repository/branches
```


**参数:**



| 参数         | 类型                 | 描述                                        |
| ---------- | ------------------ | ----------------------------------------- |
| id         | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| page       | integer（可选）        | 分页（默认值：1）                                 |
| per_page   | integer（可选）        | 默认页面大小（默认：20，最大：100）                      |


**返回值:**


```json
[
  {
    "name": "fenzhi01",
    "protected": false,
    "developers_can_push": false,
    "developers_can_merge": false,
    "commit": {
      "id": "e99ab09234cfa855a129305e7960261cf145950a",
      "message": "提交测试",
      "parent_ids": [
        "e9c5aa72c9e22592ee2611d896b730c1a95cc339"
      ],
      "authored_date": "2011-03-03T00:01:05+0000",
      "author_name": "git_user1",
      "author_email": "git_user1@tencent.com",
      "committed_date": "2011-03-03T00:01:05+0000",
      "committer_name": "git_user1",
      "committer_email": "git_user1@tencent.com",
      "title": "nihaoshijie",
      "created_at": "2011-03-03T00:01:05+0000"
      "short_id": "e99ab092"
    }
  },
  {
    "name": "fenzhi02",
    "protected": false,
    "developers_can_push": false,
    "developers_can_merge": false,
    "commit": {
      "id": "9bd9d12cbab4260bdd9d38fe1140a6cdac7cd2ea",
      "message": "test",
      "parent_ids": [
        "1230a4610ca01dd10cb5bc30d8a1b1eab98c09a1"
      ],
      "authored_date": "2011-09-19T09:09:14+0000",
      "author_name": "git_user1",
      "author_email": "git_user1@tencent.com",
      "committed_date": "2011-09-19T09:09:14+0000",
      "committer_name": "git_user1",
      "committer_email": "git_user1@tencent.com",
      "title": "666",
      "created_at": "2011-09-19T09:09:14+0000"
      "short_id": "9bd9d12c"
    }
  }
]
```

### 获取分支详情

返回项目版本库某个分支详情


```
GET /api/v3/projects/:id/repository/branches/:branch
```


**参数:**



| 参数       | 类型                | 描述                                        |
| -------- | ----------------- | ----------------------------------------- |
| id       | integer 或string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch   | string            | 分支名                                       |


**返回值:**


```json
{
  "name": "master",
  "protected": true,
  "developers_can_push": false,
  "developers_can_merge": false,
  "commit": {
    "id": "d21f748b73507a227a92c954bd3c89bf4e78e897",
    "message": "Merge branch 'fenzhi01' into 'master'\\r\
\\r\
xxx\\r\
\\r\
xxx\\r\
\\r\
See merge request !7",
    "parent_ids": [
      "9bd9d12crgd4260bdd9d38fe1140a6cdac7cd2ea",
      "e99db05604cfa385a129305e7660261cf161950a"
    ],
    "authored_date": "2012-01-01T01:11:11+0000",
    "author_name": "git_user1",
    "author_email": "git_user1@tencent.com",
    "committed_date": "2012-01-01T01:11:11+0000",
    "committer_name": "git_user1",
    "committer_email": "git_user2",
    "title": "Merge branch 'fenzhi01' into 'master'",
    "created_at": "2012-01-01T01:11:11+0000"
    "short_id": "d21f748b"
  }
}
```

### 获取保护分支详情

返回项目版本库某个 保护分支 详情


```
GET /api/v3/projects/:id/repository/branches/:branch/protect
```


**参数：**



| 参数       | 类型                | 描述                                        |
| -------- | ----------------- | ----------------------------------------- |
| id       | integer 或string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch   | string            | 分支名                                       |


**返回值：**


```json
{
  "protected": true,
  "developers_can_push": false,
  "developers_can_merge": false,
  "suggestion_reviewers": [],
  "necessary_reviewers": [],
  "name": "master",
  "commit": {
    "id": "d21f748b73507a227a92c954bd3c89bf4e78e897",
    "message": "Merge branch 'fenzhi01' into 'master'\\r\
\\r\
xxx\\r\
\\r\
xxx\\r\
\\r\
See merge request !7",
    "parent_ids": [
      "9bd9d12crgd4260bdd9d38fe1140a6cdac7cd2ea",
      "e99db05604cfa385a129305e7660261cf161950a"
    ],
    "authored_date": "2012-01-01T01:11:11+0000",
    "author_name": "git_user1",
    "author_email": "git_user1@tencent.com",
    "committed_date": "2012-01-01T01:11:11+0000",
    "committer_name": "git_user1",
    "committer_email": "git_user2",
    "title": "Merge branch 'fenzhi01' into 'master'",
    "created_at": "2012-01-01T01:11:11+0000",
    "short_id": "d21f748b"
  }
    "push_reset_enabled": true,
    "can_approve_by_creator": true,
    "auto_create_review_after_push": true,
    "approver_rule": 1,
    "necessary_approver_rule": 0,
    "merge_request_template": null,
    "path_reviewer_rules": ""
}
```

---

## 保护分支设置与分支生命周期

> 2026-12-19 与 live 官方文档对齐（此前镜像缺此节）。

### 设置保护分支

将分支设为保护分支。`push_access_level` / `merge_access_level` 有值时覆盖
`developers_can_push` / `developers_can_merge` 布尔开关。

```
PUT /api/v3/projects/:id/repository/branches/:branch/protect
```

**参数:**

| 参数                   | 类型               | 描述                                                      |
| --------------------- | ----------------- | -------------------------------------------------------- |
| id                    | integer 或 string  | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH            |
| branch                | string            | 分支名                                                    |
| developers_can_push   | boolean（可选）    | 开发者是否可推送                                          |
| developers_can_merge  | boolean（可选）    | 开发者是否可合并                                          |
| push_access_level     | integer（可选）    | 推送权限等级（0/30/40），有值时覆盖 developers_can_push    |
| merge_access_level    | integer（可选）    | 合并权限等级（0/30/40），有值时覆盖 developers_can_merge   |

**返回值:**

`200 OK`（无响应体）

### 取消分支保护

取消项目版本库某个分支的保护状态。

```
PUT /api/v3/projects/:id/repository/branches/:branch/unprotect
```

**参数:**

| 参数       | 类型                | 描述                                        |
| ---------- | ------------------ | ----------------------------------------- |
| id         | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch     | string             | 分支名                                       |

**返回值:**

`200 OK`（无响应体）

### 保护分支添加成员

为保护分支添加成员。`access_level` 取值 20=REPORTER / 30=DEVELOPER /
40=MASTER，不得低于 20 或高于 40。

```
POST /api/v3/projects/:id/branches/protected/:branch/members
```

**参数:**

| 参数          | 类型                | 描述                                        |
| ------------- | ------------------ | ----------------------------------------- |
| id            | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch        | string             | 分支名                                       |
| user_id       | integer            | 成员用户 ID                                  |
| access_level  | integer            | 权限等级（20/30/40）                          |

**返回值:**

`201 Created`（无响应体）

### 保护分支成员列表

返回保护分支的成员列表，支持分页。

```
GET /api/v3/projects/:id/branches/protected/:branch/members
```

**参数:**

| 参数       | 类型                | 描述                                        |
| ---------- | ------------------ | ----------------------------------------- |
| id         | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch     | string             | 分支名                                       |
| page       | integer（可选）     | 分页（默认值：1）                             |
| per_page   | integer（可选）     | 默认页面大小（默认：20，最大：100）            |

**返回值:**

```json
[
  {
    "id": 1,
    "user_id": 1001,
    "access_level": 40
  }
]
```

### 编辑保护分支成员权限

修改保护分支指定成员的权限等级（20/30/40）。

```
PUT /api/v3/projects/:id/branches/protected/:branch/members/:user_id
```

**参数:**

| 参数          | 类型                | 描述                                        |
| ------------- | ------------------ | ----------------------------------------- |
| id            | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch        | string             | 分支名                                       |
| user_id       | integer            | 成员用户 ID                                  |
| access_level  | integer            | 权限等级（20/30/40）                          |

**返回值:**

`200 OK`（无响应体）

### 删除保护分支成员

移除保护分支的指定成员。

```
DELETE /api/v3/projects/:id/branches/protected/:branch/members/:user_id
```

**参数:**

| 参数       | 类型                | 描述                                        |
| ---------- | ------------------ | ----------------------------------------- |
| id         | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| branch     | string             | 分支名                                       |
| user_id    | integer            | 成员用户 ID                                  |

**返回值:**

`200 OK`（无响应体）

### 分支生命周期

查询分支（或 Tag）的生命周期：创建者、删除者、最后推送人与对应时间。
`branch_name` 与 `tag_name` 互斥——`tag_name` 仅在 `branch_name` 为空时生效。

```
GET /api/v3/projects/:id/tloc/branch/lifecycle
```

**参数:**

| 参数         | 类型                | 描述                                            |
| ------------ | ------------------ | ---------------------------------------------- |
| id           | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH       |
| branch_name  | string（可选）      | 分支名（与 tag_name 互斥，填写时优先生效）           |
| tag_name     | string（可选）      | Tag 名（仅在 branch_name 为空时生效）               |

**返回值:**

```json
[
  {
    "creator": "git_user1",
    "ref_name": "release/1.0",
    "create_date": "2026-01-01T06:18:54+0000",
    "delete_user": "",
    "delete_date": null,
    "last_pusher": "git_user2",
    "last_push_date": "2026-02-01T07:00:00+0000"
  }
]
```
