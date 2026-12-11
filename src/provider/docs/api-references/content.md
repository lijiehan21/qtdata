# 内容下发

`GET /content` 一次下发数据 Lite 需要的全部内容：配方注册表（目录、归属、摘要、状态与六步实做方案同址）。

数据在持久层的 `content/recipes`：开发用 file 驱动（`QTCLOUD…` 同形的 `QTDATA_STORE_*` 配置），生产用 oss 驱动落桶。每次请求现读，改内容 = 改持久层里的那份数据，不发版、不重启，Lite 不用重新部署。

## 载荷

```json
{
  "version": 1,
  "recipes": [
    {
      "slug": "market-management",
      "name": "获取麦肯锡官网的营销案例",
      "belongsTo": "market-management 营销管理",
      "summary": "从麦肯锡官网采集营销案例，沉淀为营销管理的外部对标素材。",
      "status": "wip",
      "steps": ["可达性探测：……", "反爬头：……"],
      "goal": "拿到麦肯锡官网的营销案例清单……",
      "slots": { "source": "输入数据源", "compute": "计算环境", "output": "输出载体" },
      "deployment": { "source": "……", "compute": "……", "output": "……" },
      "acceptance": [
        {
          "id": "url-intact",
          "standard": "每条案例的链接与页面上一致，percent-encoded 未被解码或二次编码。",
          "check": "随机抽 3 条链接，与列表页 HTML 里的 href 逐字比对。",
          "evidence": "抽样链接的原文与采集结果对照。"
        }
      ]
    }
  ]
}
```

| 字段 | 说明 |
|:-----|:-----|
| `version` | 载荷契约版本，当前 `1`。Lite 不认识的版本给提示，不猜字段 |
| `recipes[].slug` | 详情路由的唯一键（Lite 走 `/recipes/<slug>`） |
| `recipes[].belongsTo` | 所属打包单元，如 `market-management 营销管理` |
| `recipes[].status` | `wip`（研发中）/ `live` |
| `recipes[].goal` | 目标：一句话说清这份配方交付什么 |
| `recipes[].slots` | 三个槽位名（输入数据源 / 计算环境 / 输出载体），方案固定这三个位置 |
| `recipes[].deployment` | 本单接入：换一个客户只改这段，验收标准不动 |
| `recipes[].acceptance[]` | 验收标准：`id` 稳定、`kind` 区分结构检查与语义检查（缺省为 `structural`）、`standard` 是判定句、`check` 是怎么判（可重跑）、`evidence` 是判完留什么 |
| `recipes[].steps` | 实做方案，按顺序的一串动作说明 |
| `recipes[].execution` | 复现证据：输入快照、执行环境、执行命令、执行记录摘要 |
| `recipes[].sample` | 样例数据：行数、交付列、样例记录 |
| `recipes[].sourceTerms` | 数据源与使用条款摘要 |
| `recipes[].versionHistory` | 版本历史，版本号由用户裁定 |

## 响应

| 场景 | 状态码 | 响应体 |
|:-----|:-------|:-------|
| 正常 | `200` | 上面的载荷，`Content-Type: application/json; charset=utf-8` |

内容端点在启动时装配好就固定，运行期不会失败，没有 5xx 分支；要换内容就发新版本。

## 跨域

允许浏览器直连（Lite 与 API 不同源）：回显 `Origin`，允许 `Authorization` 头，`OPTIONS` 预检返回 `204`。CORS 只是浏览器同源策略的配套，鉴权仍靠 JWT。

## 加一条配方

把注册表 JSON 追加一条记录（`slug` 唯一、`steps` 非空），用 `cmd/qtdata-content` 写进持久层：

```bash
# 本机 file 驱动
go run ./cmd/qtdata-content -file recipes.json

# 生产：写进 OSS 桶（凭据走 QTDATA_OSS_*）
QTDATA_STORE_DRIVER=oss QTDATA_STORE_PATH=qtdata-provider go run ./cmd/qtdata-content -file recipes.json

# 新配方按契约 v2 校验完整证据字段，校验不过拒绝写入
go run ./cmd/qtdata-content -file recipes.json -strict-v2

# 核对持久层里那份
go run ./cmd/qtdata-content
```

v2 是增量扩展，载荷版本仍为 1；字段形状与校验规则见 `docs/contracts/recipe-v2.md`。

不发版、不重启 provider，Lite 下一次请求就能读到。
