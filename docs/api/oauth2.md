# OAuth2 认证

工蜂 OAuth2：第三方应用以用户/应用身份访问工蜂 REST API 与 Git 仓库。

> 2026-12-19 与 live 官方文档对齐（此前镜像缺此节）。

## Web 应用程序流（authorization_code）

第一步：构造授权页 URL，引导用户跳转授权。回调携带 `code` 与 `state`
（防 CSRF，回调时须校验与发出时一致）：

```
GET /oauth/authorize?client_id=CLIENT_ID&redirect_uri=REDIRECT_URI&response_type=code&state=STATE
```

| 参数           | 类型    | 描述                                        |
| -------------- | ------- | ------------------------------------------- |
| client_id      | string  | 应用的 Client ID                             |
| redirect_uri   | string  | 授权回调地址（须与应用配置一致）               |
| response_type  | string  | 固定 `code`                                  |
| state          | string  | 随机串，防 CSRF                               |

第二步：回调拿到 `code` 后换 token。

## 获取 token

三种 grant 共用同一 token 端点（站点根 `/oauth/`，不在 `/api/v3/` 前缀内），
请求体为 `application/x-www-form-urlencoded` 表单（OAuth2 规范形态，
`grant_type` 区分三种 grant）：

```
POST /oauth/token
Content-Type: application/x-www-form-urlencoded
```

### authorization_code（Web 应用程序流）

| 参数           | 类型    | 描述                    |
| -------------- | ------- | ----------------------- |
| grant_type     | string  | 固定 `authorization_code` |
| client_id      | string  | 应用的 Client ID         |
| client_secret  | string  | 应用的 Client Secret     |
| code           | string  | 授权回调携带的 code      |
| redirect_uri   | string  | 与授权时一致的回调地址    |

### refresh_token（刷新 token）

以 `refresh_token` 换发新 token（无 `code` / `redirect_uri`）：

| 参数           | 类型    | 描述                    |
| -------------- | ------- | ----------------------- |
| grant_type     | string  | 固定 `refresh_token`     |
| client_id      | string  | 应用的 Client ID         |
| client_secret  | string  | 应用的 Client Secret     |
| refresh_token  | string  | 之前发放的刷新令牌        |

### client_credentials（客户端模式）

仅应用自身身份（无用户上下文）：

| 参数           | 类型    | 描述                    |
| -------------- | ------- | ----------------------- |
| grant_type     | string  | 固定 `client_credentials` |
| client_id      | string  | 应用的 Client ID         |
| client_secret  | string  | 应用的 Client Secret     |

### token 响应（三种 grant 同形）

```json
{
  "access_token": "ddwnTYP0bBSWaDPD7_NY",
  "token_type": "bearer",
  "expires_in": 7200,
  "refresh_token": "rk_nYQ8r3fF2a1B"
}
```

| 字段           | 类型    | 描述                                        |
| -------------- | ------- | ------------------------------------------- |
| access_token   | string  | 访问令牌                                     |
| token_type     | string  | 固定 `bearer`                                |
| expires_in     | integer | 有效期（秒），默认 7200                       |
| refresh_token  | string  | 刷新令牌（client_credentials 模式无此字段）   |

注意：用 refresh_token 换发的新 token 在**旧 token 刷新之前保持无效**
（官方语义；即刷新动作是唯一激活点，SDK 原样透传该行为）。

## 访问工蜂 REST API

携带 token 访问 API 有两种形态：

1. URL 参数：`access_token=TOKEN`
2. HTTP Header：`OAUTH-TOKEN: TOKEN`

SDK 取 **`OAUTH-TOKEN` 头形态**（不把 token 暴露在 URL/日志里）。

## 克隆工蜂 Git 存储库

```
git clone http://oauth2:TOKEN@git.code.tencent.com/team/project.git
```

用户名固定 `oauth2`，密码位置填 access_token。
