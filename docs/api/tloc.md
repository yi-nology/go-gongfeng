# 代码行统计（tloc）

项目内代码行统计：按天/按用户/按语言/按文件查询提交次数与代码行增量。

> 2026-12-19 与 live 官方文档对齐（此前镜像缺此节）。
>
> 注意：本域在官方文档站为侧边栏未列出的孤儿页 statisticsCodeLine；
> `users/:uid` 与 `users/:user_id` 在文档中为同一端点的占位符双拼写。

## 公共查询参数

除 `users/:user_id` 两个端点外，其余端点共用以下查询参数
（`begin_date` / `end_date` 必填）：

| 参数          | 类型               | 描述                                                          |
| ------------- | ------------------ | ------------------------------------------------------------ |
| id            | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH（URL 编码）    |
| begin_date    | string             | **必填**，开始时间，格式 `yyyy-MM-dd'T'HH:mm:ssZ`（时区部分需 URL 编码，如 `+08:00` → `%2B08%3A00`；SDK 经 go-querystring 自动编码） |
| end_date      | string             | **必填**，结束时间，格式同上                                   |
| branch_name   | string（可选）      | 分支名                                                        |
| timezone      | integer（可选）     | 时区偏移，取值 -11~11（默认 0）                                |
| commit_limit  | integer（可选）     | 单次统计的提交行数过滤（默认 3000，file/diff 默认 1000；0 = 不过滤） |
| lang          | string（可选）      | 语言过滤（如 `go`）                                            |
| author        | string（可选）      | 用户名过滤                                                     |
| white_paths   | string（可选）      | 路径白名单，逗号分隔（如 `cmd/,internal/`）                     |
| black_paths   | string（可选）      | 路径黑名单，逗号分隔（如 `*_test.go`）                          |
| page          | integer（可选）     | 分页页号（file/diff 默认 5000 条/页）                          |

## 按天统计提交次数

按天查询提交次数与提交用户数。

```
GET /api/v3/projects/:id/tloc/daily/count
```

**返回值:**

```json
[
  {
    "day": "2026-01-01",
    "commit_user_count": 2,
    "commit_count": 5
  }
]
```

| 字段                | 类型    | 描述           |
| ------------------- | ------- | -------------- |
| day                 | string  | 日期           |
| commit_user_count   | integer | 提交用户数      |
| commit_count        | integer | 提交次数        |

## 按天统计代码行增量

按天查询代码行增量。

```
GET /api/v3/projects/:id/tloc/daily/diff
```

**返回值:** 行增量结构（见下文「行增量公共字段」）。

## 按用户统计代码行增量

查询各用户的代码行增量。

```
GET /api/v3/projects/:id/tloc/user/diff
```

**返回值:** 行增量结构（见下文「行增量公共字段」）。

## 按语言统计代码行增量

查询各语言的代码行增量。

```
GET /api/v3/projects/:id/tloc/lang/diff
```

**返回值:** 行增量结构（见下文「行增量公共字段」）。

## 文件级代码行明细

查询文件级提交明细（分页默认 5000 条/页，`page` 显式翻页）。

```
GET /api/v3/projects/:id/tloc/file/diff
```

**返回值:** 行增量结构（见下文「行增量公共字段」）。

## 指定用户代码行增量

查询指定用户的代码行增量。

```
GET /api/v3/projects/:id/tloc/users/:user_id/diff
```

**参数:**

| 参数      | 类型                | 描述                                        |
| --------- | ------------------ | ----------------------------------------- |
| id        | integer 或 string   | id = 项目唯一标识或NAMESPACE_PATH/PROJECT_PATH   |
| user_id   | integer            | 用户 ID（文档 `users/:uid` 与 `users/:user_id` 为同一端点的占位符双拼写） |
| （公共查询参数同上，begin_date / end_date 必填） | | |

**返回值:** 行增量结构（见下文「行增量公共字段」）。

## 指定用户各语言代码行增量

查询指定用户的各语言代码行增量。

```
GET /api/v3/projects/:id/tloc/users/:user_id/lang
```

**参数:** 同「指定用户代码行增量」。

**返回值:** 行增量结构（见下文「行增量公共字段」）。

## 行增量公共字段

daily/diff、user/diff、lang/diff、file/diff、users/:user_id/diff、
users/:user_id/lang 六个端点的响应均为如下结构的数组
（按维度返回对应字段，其余维度为空）：

```json
[
  {
    "day": "2026-01-01",
    "username": "git_user1",
    "lang": "go",
    "path": "cmd/root.go",
    "commit": "6269835cafdd2356d8b8d4a4e3738c79206c1d06",
    "time": "2026-01-01T06:18:54+0000",
    "source_add": 100,
    "source_mod": 10,
    "source_del": 5,
    "comment_add": 2,
    "comment_mod": 1,
    "comment_del": 0,
    "blank_add": 3,
    "blank_mod": 0,
    "blank_del": 0,
    "commit_count": 4,
    "commit_file_count": 2
  }
]
```

| 字段               | 类型    | 描述                 |
| ------------------ | ------- | -------------------- |
| day                | string  | 日期                  |
| username           | string  | 用户名                |
| lang               | string  | 语言                  |
| path               | string  | 文件路径              |
| commit             | string  | 提交 SHA              |
| time               | string  | 提交时间              |
| source_add         | integer | 源码新增行数           |
| source_mod         | integer | 源码修改行数           |
| source_del         | integer | 源码删除行数           |
| comment_add        | integer | 注释新增行数           |
| comment_mod        | integer | 注释修改行数           |
| comment_del        | integer | 注释删除行数           |
| blank_add          | integer | 空行新增行数           |
| blank_mod          | integer | 空行修改行数           |
| blank_del          | integer | 空行删除行数           |
| commit_count       | integer | 提交次数              |
| commit_file_count  | integer | 提交文件数            |
