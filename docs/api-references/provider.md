# 数据接口

qtdata 的接口做两件事：读配方内容、维护配方。请求与响应都是 JSON。

## 基址与约定

| 项 | 值 |
|:---|:---|
| 基址 | `https://api.quanttide.com/qtdata` |
| 鉴权 | 读内容匿名；写内容要身份云 Bearer token |
| 跨域 | 浏览器可直连：`OPTIONS` 预检由网关应答回 `200`，放行 `Authorization` 与各方法 |
| 成功响应 | JSON |
| 失败响应 | `{"error": "..."}`（内容端点）或 `{"error": {"code": "...", "message": "..."}}`（其余端点） |

## 端点

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查，回 `{"status":"ok"}` |
| GET | `/recipes/` | 内容下发：配方注册表 + `version`，见下节 |
| GET | `/recipes` | 导出注册表原文，维护流程取底稿与核对 |
| PUT | `/recipes` | 整体替换注册表（身份云 Bearer），先校验后写 |
| GET/POST | `/datasets` | 数据集列表 / 新建 |
| GET/PUT/DELETE | `/datasets/{id}` | 单条数据集 |
| GET/POST | `/projects` | 项目列表 / 新建 |
| GET/PUT/DELETE | `/projects/{id}` | 单个项目 |
| GET | `/projects/{id}/summary` | 项目进度自然语言摘要（只读聚合） |
| GET/POST | `/tasks` | 任务列表 / 新建 |
| GET/PUT/DELETE | `/tasks/{id}` | 单个任务 |

数据集 / 项目 / 任务的三组 CRUD 与项目进度摘要未挂网关，只在 FC 直连地址可达（排查用）；表中其余端点都走公网基址。

## 内容载荷

`GET /recipes/` 一次下发配方站与观测面要的全部内容：

```json
{
  "version": 1,
  "recipes": [
    {
      "slug": "demo-alpha",
      "name": "示例配方",
      "belongsTo": "demo-group 示例分组",
      "status": "wip",
      "summary": "一句话说明这条配方交付什么。",
      "goal": "目标：交付什么、换个人能不能重跑出来。",
      "steps": ["步骤一：做什么，不合规的数据怎么处理"],
      "slots": { "source": "输入数据源", "compute": "计算环境", "output": "输出载体" },
      "deployment": { "source": "本单接入的来源", "compute": "本单接入的算力", "output": "本单接入的交付形态" },
      "acceptance": [
        { "id": "stable-id", "standard": "判定句", "check": "怎么判（可重跑）", "evidence": "判完留什么证" }
      ],
      "input": [{ "name": "字段名", "type": "string", "doc": "含义", "constraint": "必填/值域" }],
      "output": [{ "name": "字段名", "type": "string", "doc": "含义", "guarantee": "承诺" }]
    }
  ]
}
```

| 字段 | 说明 |
|:-----|:-----|
| `version` | 载荷契约版本，当前 `1`；客户端不认识的版本给提示，不猜字段 |
| `recipes[].slug` | 配方唯一键，详情路由用它 |
| `recipes[].belongsTo` | 所属分组，形如 `demo-group 示例分组` |
| `recipes[].status` | `wip`（研发中）/ `live`（已上架） |
| `recipes[].goal` | 目标：这条配方交付什么 |
| `recipes[].steps` | 实做方案，按执行顺序 |
| `recipes[].slots` | 三个槽位名，方案固定这三个位置 |
| `recipes[].deployment` | 本单接入：换一个客户只改这段，验收标准不动 |
| `recipes[].acceptance[]` | 验收标准：`id` 稳定，`standard` 判定句，`check` 怎么判，`evidence` 留什么证 |
| `recipes[].input[] / output[]` | 交付契约：输入约束与输出承诺 |

读不到内容时回 `503`，不返回空列表——内容缺失是故障，不是「零条配方」。

## 内容维护

`PUT /recipes` 整体替换注册表，请求体是 JSON 数组本身（与 `GET /recipes` 的响应同形），维护流程取底稿、编辑、写回：

```bash
curl -s https://api.quanttide.com/qtdata/recipes > recipes.json
curl -X PUT https://api.quanttide.com/qtdata/recipes \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  --data-binary @recipes.json
```

服务端先校验后写，校验不过回 `400` 且不落盘：整体是 JSON 数组（`null` 不算）、`slug` 非空且不重复、`status` 取 `wip`/`live`、`steps` 非空、验收标准 `id` 非空且配方内不重复。成功回 `200`，回执 `{"count":2,"slugs":["demo-a","demo-b"]}`。写入不发版、不重启，下一次 `GET /recipes/` 即是新内容。

## 错误码

| HTTP | 场景 |
|:-----|:-----|
| 400 | 请求体不合法或校验不过；缺必填字段 |
| 401 | 没带 token，或 token 已失效 |
| 404 | 记录不存在 |
| 413 | 注册表请求体超过 4 MiB |
| 500 | 持久层读写失败 |
| 502 | 身份云不可用（写入的上游故障） |
| 503 | 内容读不到（持久层没有这份内容，或对象存储不可达） |
