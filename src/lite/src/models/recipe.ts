// 配方模型：字段与 provider 下发的 GET /content 载荷一致。
// lite 只留壳，内容由 qtdata-provider 下发，这里不存任何配方数据。
//
// 配方是标准化单元的契约：槽位与产品分开——槽位固定三个，具体产品写在 deployment 里，
// 换一个客户只改这一处，验收标准不动。
export interface Criterion {
  id: string
  /** 缺省为 structural；semantic 表示语义准确性检查 */
  kind?: 'structural' | 'semantic'
  standard: string
  /** 怎么判：可执行的一步，最好能重跑 */
  check: string
  /** 判完留什么证据 */
  evidence: string
}

/** 复现证据：相同输入快照与配方得到同一份输出 */
export interface Execution {
  snapshot: string
  image: string
  command: string
  log: string
}

/** 样例数据：行数、交付列、样例记录 */
export interface Sample {
  rows: number
  columns: string[]
  preview: Record<string, unknown>[]
}

/** 数据源与使用条款 */
export interface SourceTerms {
  source: string
  terms: string
  note: string
}

/** 版本历史；版本号由用户裁定 */
export interface VersionEntry {
  version: string
  date: string
  note: string
}

export interface Slots {
  source: string
  compute: string
  output: string
}

export interface Deployment {
  source: string
  compute: string
  output: string
}

export interface Recipe {
  slug: string
  name: string
  belongsTo: string
  summary: string
  status: 'wip' | 'live'
  steps: string[]
  /** 目标：一句话说清这份配方交付什么 */
  goal?: string
  slots?: Slots
  /** 本单接入：换一个客户只改这里 */
  deployment?: Deployment
  /** 验收标准：一条一个可判定的结果，随 check 与 evidence 一起定义 */
  acceptance?: Criterion[]
  /** 契约 v2：交付证据，缺省时按 v1 形状渲染 */
  execution?: Execution
  sample?: Sample
  sourceTerms?: SourceTerms
  versionHistory?: VersionEntry[]
}
