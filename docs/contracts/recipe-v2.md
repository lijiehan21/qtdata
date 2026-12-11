# 配方契约 v2

## 要解决的问题

对外页面承诺可复现与溯源，但公开配方只给到目标、步骤与验收判法。客户无法在下单前判断配方是否可复用，也无法在交付后自行核验。v2 给配方补上可核验的证据。

## 口径与范围

- 可复现指：同一份输入快照与同一份配方重跑得到同一份输出。外部站点版面与安全验证不在承诺内。
- v2 是增量扩展，载荷 `version` 仍为 1；旧配方继续可读。
- 优先场景：面板数据可行性画像。真实内容由业务侧导入持久层，仓库不存真实数据。
- 计价、版本号与发布由用户决定，本次不改。

## 字段

| 字段 | 内容 |
|------|------|
| `execution` | `snapshot` 输入快照、`image` 执行环境、`command` 执行命令、`log` 执行记录摘要 |
| `sample` | `rows` 样例行数、`columns` 交付列、`preview` 样例记录 |
| `sourceTerms` | `source` 数据源、`terms` 条款摘要、`note` 复制范围说明 |
| `versionHistory` | 每项 `version`、`date`（`YYYY-MM-DD`）、`note` |
| `acceptance[].kind` | `structural`（结构检查）或 `semantic`（语义检查），缺省 `structural` |

## strict 校验

`qtdata-content -strict-v2` 要求上述字段齐全，且至少一条验收项为 `semantic`；不带该参数时按 v1 行为导入。校验失败报出具体 slug 与字段名。

## 示例

以下值全部编造，只说明形状：

```json
{
  "slug": "demo-panel-profile",
  "execution": {"snapshot":"snap-demo","image":"example/runner:1","command":"run demo","log":"示例执行记录"},
  "sample": {"rows":1,"columns":["variable","year"],"preview":[{"variable":"demo_var","year":2000}]},
  "sourceTerms": {"source":"示例数据源","terms":"示例条款","note":"仅整理元数据"},
  "versionHistory": [{"version":"示例版本","date":"2026-01-01","note":"示例记录"}],
  "acceptance": [{"id":"demo-values","kind":"semantic","standard":"示例语义标准","check":"示例判法","evidence":"示例证据"}]
}
```
