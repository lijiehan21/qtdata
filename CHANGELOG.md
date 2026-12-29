# Changelog

## [Unreleased]

### 修复

- 路线图链接改指 scope 根：`src/cli`、`src/provider` 的开发指南由已并入的 `docs/dev-guide/roadmap.md` 改为 `../../ROADMAP.md`；`src/provider/ROADMAP.md` 的「开发指南」改指 `docs/dev-guide/index.md`

### 新增

- `GET /projects/{id}/summary`：按已有任务状态只读聚合项目进度摘要（当前阶段、按类型分组的完成情况、近 7 天变化）；`Task` 增加 `projectId` 字段以按项目筛选，`PUT` 整体替换时须原样回传
- 展示站上线：桶 `qtdata-site` + CDN `data.quanttide.com`，`site/*` tag 触发构建部署；首页改版为九区块，副题讲清「通过平台提供数据处理服务」，并分出两条交付路径（有现成配方按配方执行、无对应配方继续定制且报价更高）

### 变更

- 文档站上线：`docs/` 按 qtconsult 体例成站（介绍、用户指南、API参考、开发者指南、部署），`docs/*` tag 构建 MyST 站并上传 OSS、刷新 CDN，入口 <https://docs.data.quanttide.com>（首版 docs/v0.1.0-alpha.1）
- 配方数据不再随 provider 版本走：内容放持久层、按请求读出，上线一条配方只需导入数据，不发版、不重启；新增 `GET /recipes`（导出）与 `PUT /recipes`（整体替换）端点（写要身份云 Bearer），原 `cmd/qtdata-content` 命令下线
- 数据集 / 项目 / 任务改为持久存储，服务重启不丢
- 内容端点去掉 `/content` 前缀：`GET /content` → `GET /recipes/`（载荷），`GET/PUT /content/recipes` → `GET/PUT /recipes`；网关路由与 lite / studio 同步

### 移除

- recipe-claims 整组 API 与认领客户端功能下线（2026-12-14 用户裁定）：provider 四个 `/recipe-claims` 端点连同 `model.RecipeClaim` 与上架判定链路，lite 的已认领/未认领与「我的」页，studio 的认领单与导航入口

### 文档

- ROADMAP 归位各 scope 顶层（`src/{cli,lite,provider,studio,site}/ROADMAP.md`、`tests/`、`tests/screens/`），禁止再放 `docs/dev-guide/`：存量 6 个全部迁出、移空的 dev-guide 目录已清，引用同步到 README 与 AGENTS 文档索引
- AGENTS 文档索引清掉三行指向已删除文件的条目（根 `ROADMAP.md`、`docs/pmd/`、`docs/ixd/`），补上 cli 与 site 两行

## [0.1.0] - 2026-12-10

### 发布工程

- CHANGELOG 版本标题统一为裸版本（`## [0.1.3]`）：provider / studio 原带 scope 前缀，`qtcloud-devops` 按剥掉 scope 的裸版本查，导致 provider 恒报「版本冲突」、studio 解析失败使 audit 假通过且 Release notes 为空
- 补齐缺失的 GitHub Release：`provider/v0.1.0`–`v0.1.3`、`lite/v0.1.0`–`v0.1.3`、`studio/v0.0.1` 共 9 个，notes 取自 CHANGELOG；studio 既有 Release 的空 body 全部补齐，27 个 tag 的 body 与 CHANGELOG 一致
- 14 个 alpha / beta / rc Release 补标 Pre-release（此前只有 alpha.1 标了），预发布不再显示为正式版

### 运维

- 网关补认领三支路由（`/qtdata/api/v1/qtdata/recipe-claims` 及 `{id}`），透传 `Authorization`；此前这些路径走网关一律 404。台账与写结论两支已随 v0.1.3 一并下架删除（先 `AbolishApi` 再 `DeleteApi`，直接删会报 `DependencyViolationApi`）
- terraform 补 provider 身份配置：`QTDATA_API_BASE_URL=https://api.quanttide.com`（不再有机器令牌变量）

## [0.0.1] - 2026-05-14

### 新增
- **Provider**: FastAPI 服务端，支持 Project/Task CRUD，集成 `fastapi-quanttide-project`
- **Studio**: Flutter 数据服务看板客户端，支持需求探索→约定启动→执行监控→验收交付四列看板
- **E2E 测试**: 基于 xdotool + httpx 的端到端测试框架，覆盖 provider 启停、Flutter 窗口操作、截图/录屏
- **Service 测试**: provider 与 studio 对接场景测试
- 项目文档：PRD、BRD、架构设计、ROADMAP
