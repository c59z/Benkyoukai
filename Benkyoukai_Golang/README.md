# Benkyoukai Go 开发环境

完整 Docker 部署入口是仓库根目录的 `start.cmd` 和 `stop.cmd`。单独开发 Go 时可以只启动 MySQL 和 Redis。

## 启动依赖服务

从 `Benkyoukai_Golang` 目录运行：

```powershell
docker compose up -d --wait mysql redis
docker compose ps
```

MySQL 初次创建数据卷时，会自动导入 `../SQL/benkyoukai.sql`，包括表结构和初始数据。后续重启会保留数据，不会重新导入 SQL。

默认连接信息（仅限本机开发）：

| 服务 | 地址 | 数据库 | 用户 | 密码 |
| --- | --- | --- | --- | --- |
| MySQL | `127.0.0.1:3306` | `benkyoukai` | `benkyoukai` | `benkyoukai_dev` |
| Redis | `127.0.0.1:6379` | `0` | — | 无 |

MySQL root 默认密码为 `benkyoukai_root_dev`，只允许在容器内本地登录。服务端口只绑定本机，默认密码不得用于生产环境。

GORM MySQL DSN（示例）：

```text
benkyoukai:benkyoukai_dev@tcp(127.0.0.1:3306)/benkyoukai?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

## 从数据库生成 GORM 模型

生成器使用 GORM Gen 读取实际数据库的元数据，不执行迁移，不修改数据库。

```powershell
go run ./cmd/genmodel
```

输出目录为 `internal/model`。现有手写的 `article.go` 保留，其余 10 张表对应的 `*.gen.go` 由生成器维护。生成文件会在再次运行时更新，不建议手动修改。

如修改 Compose 默认的 `MYSQL_PORT` 或 `MYSQL_PASSWORD`，请在运行 Compose 和生成器前设置相同的环境变量；也可通过 `BENKYOUKAI_DSN` 为生成器指定其他数据库连接。更改已有数据卷的密码需要在数据库内单独处理，并非修改环境变量即可生效。

## 停止或恢复服务

```powershell
docker compose stop mysql redis
docker compose up -d --wait mysql redis
```

`docker compose down` 会移除容器和网络，但保留数据卷。不要在需要保留数据库时使用 `docker compose down -v`。

## Go 后端基础模板

参考 `blog-go` 的配置、初始化、JWT、Bcrypt 及响应封装，适配 Benkyoukai 原有目录结构和数据库。当前只有原来的 `/hello` 测试路由，尚未实现登录、注册等业务接口。

| 目录 | 作用 |
| --- | --- |
| `internal/config` | 读取 YAML 配置；MySQL DSN、服务器地址等配置方法 |
| `internal/database` | GORM MySQL 连接池、Redis v9 客户端及连通性检查 |
| `pkg/jwt` | Access Token / Refresh Token 签发与校验 |
| `pkg/hash` | Bcrypt 密码哈希与校验，兼容原 Spring Security 密码格式 |
| `pkg/response` | 原 Java API 兼容的 `code`、`msg`、`data` 响应 |
| `internal/middleware` | JWT 访问令牌鉴权与获取 Claims |
| `internal/router` | 公共、鉴权路由分组 |
| `internal/initialize` | 配置、MySQL、Redis、JWT、路由的独立启动入口 |
| `internal/server` | 进程内共享 Server 单例，持有 Config、DB、Redis、JWT、Router |

启动时 `cmd/server/main.go` 获取 `server.Instance()`，按顺序调用 `initialize` 包中各自独立的初始化函数，并将结果保存到单例上。初始化函数内部记录错误并立即停止失败的启动，无需在 `main` 中逐项检查 `error`。所有服务初始化成功后才监听 HTTP，正常返回时统一关闭共享客户端。

后续业务代码可共享 `server.Instance().DB`、`server.Instance().Redis` 等对象，无需重新建立连接，或在初始化 handler/service 时传入这些对象。请勿在启动初始化前访问尚未赋值的字段。

先启动 Docker 依赖，再从 Go 模块根目录本地运行（不会将 Go 服务部署到 Docker）：

```powershell
docker compose up -d --wait mysql redis
go run ./cmd/server
```

默认地址为 `http://127.0.0.1:8080/hello`，可使用 `config/config.yaml` 中的 `system.port` 或 `BENKYOUKAI_PORT` 修改。

### JWT 配置

`config/config.yaml` 为共享配置，`config/config.local.yaml` 为可选本地覆盖文件（已被 Git 忽略）。使用两个不同、至少 32 字节的随机密钥，并通过本地 YAML 中的 `jwt.access_token_secret` / `jwt.refresh_token_secret` 或环境变量 `BENKYOUKAI_JWT_ACCESS_SECRET` / `BENKYOUKAI_JWT_REFRESH_SECRET` 提供。不要把真实密钥提交到 Git。

默认 Access Token 有效期 2h，Refresh Token 168h（7 天），采用 HS256。鉴权支持旧前端的 `token` 请求头，也支持 `Authorization: Bearer <token>` 和 `x-access-token`。旧 Java 签发的 Token 不会被新实现接受；切换后端时需要重新登录。

路由通过 `Router.Public` 和 `Router.Protected` 进行分组，后者使用 JWT 中间件。当前中间件只验证访问令牌本身，Redis 登录会话、登出撤销、管理员权限和自动刷新逻辑会在相应业务迁移时实现。

现有 Vue 拦截器读取 `response.data.code`，因此业务响应沿用原 Java 的 `200`、`401`、`403` 等 code 并经 HTTP 200 返回；不要直接套用参考博客的 `0/7` 编码。

验证模板：

```powershell
go test ./...
```
