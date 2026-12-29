# Changelog

## [0.1.6] - 2026-12-14

### Added
- 新增文档站首版，并接入 deploy-docs 部署流水线
- 配方维护支持通过 API 进行操作

### Changed
- 配方维护由命令行方式改为 API 方式
- 文档中的路线图链接改为指向 scope 根目录的 ROADMAP.md
- 测试夹具统一替换为编造的假数据，清除真实配方痕迹

### Fixed
- 健康检查接口统一为 `GET /healthz`
- 内容仅从持久层读取，补齐上架判定与导入校验逻辑

### Removed
- 移除 `cmd/qtdata-content` 命令行工具

## [未发布]

### 新增

- `GET /projects/{id}/summary`：按已有任务状态只读聚合项目进度摘要（当前阶段、按类型分组的完成情况、近 7 天变化）；`Task` 增加 `projectId` 字段以按项目筛选，`PUT /tasks/{id}` 整体替换时须原样回传

### 变更

- 内容端点路径改造，去掉 `/content` 前缀：`GET /content` → `GET /recipes/`（载荷），`GET/PUT /content/recipes` → `GET/PUT /recipes`（导出与整体替换）；网关与两端消费方同步

### 移除

- recipe-claims 整组 API（`POST/GET /recipe-claims`、`GET /recipe-claims/all`、`GET /recipe-claims/{id}`）：认领功能整体下线，`model.RecipeClaim`、`NewRecipeCatalog`、`content.LiveSlugs` 一并删除；内容写入仍走身份云鉴权（`authenticateUser` 移入 `internal/api/content.go`）

## [0.1.5] - 2026-12-10

### 变更

- **内容不再硬编码进二进制**：`GET /content` 改为按请求从持久层读 `content/recipes`，装配 `version` 闸门载荷；`go:embed` 与 `internal/content/data/recipes.json` 移除。上线一条配方 = 导入一次数据，不发版、不重启；读不到时回 503，不拿空列表冒充「零条配方」
- **持久层补齐 oss 驱动**：`store` 增加阿里云 OSS 实现（集合 → 前缀，id → `<集合>/<id>.json`），生产 FC 用 `QTDATA_STORE_DRIVER=oss`；数据集 / 项目 / 任务不再落 `/tmp`，实例重启不丢
- `store.Store` 增加 `Put(collection, id, data)`：按指定 id 写入、不存在则建，内容数据用它，不靠随机 id
- 认领的配方白名单改从持久层现读（`NewRecipeCatalog(store)`），改内容不用重启

### 新增

- `cmd/qtdata-content`：内容导入与导出。`-file recipes.json` 写入持久层、`-dry-run` 只校验、不带 `-file` 导出到 stdout

## [0.1.4] - 2026-12-10

### 变更

- **路径去掉 `/api/v1/qtdata` 前缀**：`/datasets`、`/projects`、`/tasks`、`/recipe-claims` 落到根（`/content`、`/health` 本就在根）。禁止 `/api/v1/` 与 `qtdata` 段——`/qtdata/api/v1/qtdata/recipe-claims` 这种双段路径不再存在
- 网关同步：外部 `/qtdata/*` 后端路径改为新路径，旧 `/qtdata/api/v1/qtdata/*` 三条下线（已发布 API 不许改路径，只能下线→删除→新建）

### 新增

- `GET /recipe-claims/all`：全量认领，观测面（studio）的数据源。未登录 401，登录即可读全量；暂不区分角色——身份云 userinfo 没有角色字段，角色口径定了再收，不自造 admin 语义

## [0.1.3] - 2026-12-09

删掉机器令牌那一层：验证结论归量潮数据云，qtdata 不再接收写入。

### 移除

- `PUT /api/v1/qtdata/recipe-claims/{id}/acceptance`（写验证结论）、`GET /api/v1/qtdata/recipe-claims/all`（全量台账）
- `QTDATA_API_TOKEN` 配置与令牌守卫、terraform 变量 `api_token`
- 认领记录上的 `marks` / `history` / 派生 `verified` / `progress` 字段
- 删掉 `scripts/run-recipe-market-management.mjs`：它以验证方身份写结论，职责已归数据云的验证任务

## [0.1.2] - 2026-12-09

配方契约化落地，并把验证职责归位到量潮数据云。

### 新增

- 配方契约字段：`goal`、`slots`、`deployment`、`acceptance[]`（每条带 `id` / `standard` / `check` / `evidence`），Lite 详情页按四段渲染；`market-management` 补全为可执行契约
- 认领与判定接口：`GET/POST /api/v1/qtdata/recipe-claims`、`GET /api/v1/qtdata/recipe-claims/{id}`、`GET /api/v1/qtdata/recipe-claims/all`、`PUT /api/v1/qtdata/recipe-claims/{id}/acceptance`
- `verified` 与 `progress` 由契约算出：`acceptance` 每条都由验证方判通过且带证据才算 `verified`，否则停在 `progress` 的分数上
- `scripts/run-recipe-market-management.mjs`：把麦肯锡配方真跑一遍，按五条验收标准判定并把证据写回 provider——第一轮 3/5（解析过窄、发布日期未落地），修好解析与 `post-date` 抽取后第二轮 5/5，两轮十条留痕都在

### 变更

- 认领走身份云：`owner` / `username` 由 `<api_base_url>/qtcloud-auth/userinfo` 回填，客户端传什么都不采纳；配置项 `QTDATA_API_BASE_URL`（默认 `https://api.quanttide.com`）与 `QTDATA_API_TOKEN`
- 判定权归跑过一遍的一方：写验证结论与读全量台账要机器令牌（人身份 401）；`by` 语义改为 `verifier`，默认 `qtcloud-data`；`evidence` 必填，改判不覆盖、`history` 追加
- `scripts/run-recipe-market-management.mjs` 改为验证方代理：机器令牌写结论，不再自己造认领记录
- 配方实测回流：`market-management` 的步骤按这一轮复跑改准——国际站与国际站都要探（2026-12-09 两边都 200，早前「国际站不可达」属环境差异）、正文链接的 `<a>` 形态与导航筛法、详情页 `post-date` 取发布日期、命中 24 取 7
- provider 内容契约文档补字段说明

### 部署

- `manifests/terraform`：FC 环境变量补 `QTDATA_API_BASE_URL` 与 `QTDATA_API_TOKEN`（变量 `api_token`，空则不鉴权）
- API 网关补五支路由：`/qtdata/api/v1/qtdata/recipe-claims`（GET/POST）、`/all`、`/{id}`、`/{id}/acceptance`（PUT），均透传 `Authorization`

### 版本

- `provider/v0.0.1` 标签改标为 `provider/v0.1.0`：原标签落在 2026-05-14 的 FastAPI 版提交上，与 CHANGELOG 记录的 v0.1.0（Go 重写，2026-09-24）对不上；现指向 `8d77507`，序列回到 `0.1.0 → 0.1.1 → 0.1.2`

## [0.1.1] - 2026-12-08

### Added

- `GET /content`：Lite 内容载荷一次下发（`{"version":1,"recipes":[…]}`）。数据在 `internal/content/data/recipes.json`，`go:embed` 原样下发，不经 store、无写端点；与 qtclass provider 同形，改内容 = 改 JSON 再发一版
- `internal/middleware`：CORS（回显 Origin、允许 Authorization、`OPTIONS` 204），供跨源的 Lite 直连
- `cmd/server`：路由组装提为 `buildRouter(st)`，内容路由与三个 CRUD 资源同处注册，CORS 包在最外层

### 部署

- `manifests/terraform`：FC 3.0 容器函数 `qtdata-prod`（端口 8000，环境变量 `QTDATA_ADDR` / `QTDATA_STORE_PATH` / `QTDATA_LOG_FORMAT`）+ FC 默认角色与 HTTP 触发器；state 存 `oss://quanttide-terraform-state/qtdata/terraform.tfstate`
- `src/provider/Dockerfile`：多阶段构建静态二进制，运行时非 root
- `.github/workflows/deploy-provider.yml`：tag `provider/*` 触发——质量门禁 → 构建推 ACR `quanttide/qtdata-provider` → terraform apply
- 容器内只有 `/tmp` 可写，filestore 落 `/tmp/qtdata-store`：实例重启即失，CRUD 不承诺持久，持久化待 S3 驱动

### 文档

- `docs/` 重排为 user-guide / dev-guide / api-references 三类：新增 [接口参考·内容](docs/api-references/content.md)（载荷字段、状态码、跨域、加一条配方的流程），原 `docs/usage.md` 与根部 `ROADMAP.md` 拆入两类目录；README 与接口参考总表同步
- `docs/dev-guide/index.md`：目录落位加 `content/` 与 `middleware/`，服务边界由「只做资源存取」改为「资源存取 + 内容只读下发」

## [0.1.0] - 2026-09-24

Go 重写：Python FastAPI → Go 全量迁移；`examples/dataset-api` 整合进 provider。

### Added

- 服务骨架：`cmd/server` 装配（config → store → 路由 → 日志 → 优雅关闭）
- 配置：`internal/config`，JSON 文件 + `QTDATA_*` 环境变量覆盖（兼容无前缀旧名）
- 存储：`internal/store` — Store 接口 + filestore（本地 JSON 持久化，S3 预留），替代内存 dict
- 数据集 CRUD：`/api/v1/qtdata/datasets`（自 `examples/dataset-api` 整合）
- 项目 CRUD：`/api/v1/qtdata/projects`（接续 Python 版 Project 能力）
- 任务 CRUD：`/api/v1/qtdata/tasks`（接续 Python 版 Task 能力）
- 统一错误响应 `{"error": {"code", "message"}}` 与 `log/slog` 日志

### Changed

- 路由统一挂载 `/api/v1/qtdata/*`（原 `/projects`、`/tasks` 无前缀）
- 创建返回 `201` 并由服务端分配 id；更新统一 `PUT`（原 `PATCH`）

### Removed

- Python 实现：`app/`、`test/`、`pyproject.toml`、`uv.lock`

### Tests

- store / api / config 单元测试，httptest 覆盖三资源 CRUD 与校验

## [0.0.1] - 2026-05-14

### 新增

- FastAPI 服务脚手架，基于 `fastapi-quanttide-project` 的 Project/Task CRUD 路由
- 服务端模块结构：`app/main.py` 入口 + 分层模块
- Provider-Studio 集成：API 客户端与数据看板状态同步
- Service 测试覆盖 provider 与 studio 对接场景
