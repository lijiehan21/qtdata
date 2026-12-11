// 测试夹具：内容是编的假数据，形状照 GET /content 的契约，值一律不取自线上配方。
// 真实链路（provider → lite）由服务端测试与部署后的人工核验覆盖，单测不靠真实数据。
import type { Content } from '../services/content'
import type { Recipe } from '../models/recipe'

const demoAlpha: Recipe = {
  slug: 'demo-alpha',
  name: '示例配方甲',
  belongsTo: 'demo-group 示例分组',
  summary: '示例摘要：这份配方只存在于测试里。',
  status: 'wip',
  goal: '示例目标：交付一份编造的数据集。',
  steps: ['步骤一：探测入口', '步骤二：取清单', '步骤三：整理成记录'],
  slots: { source: '输入数据源', compute: '计算环境', output: '输出载体' },
  deployment: { source: '示例站点', compute: '本机', output: '示例 JSON' },
  acceptance: [
    { id: 'demo-reachable', kind: 'structural', standard: '示例标准甲', check: '示例判法甲', evidence: '示例证据甲' },
    { id: 'demo-values', kind: 'semantic', standard: '示例标准乙', check: '示例判法乙', evidence: '示例证据乙' },
  ],
  execution: { snapshot: '示例快照', image: '示例环境', command: '示例命令', log: '示例执行记录' },
  sample: { rows: 1, columns: ['示例列'], preview: [{ '示例列': '示例值' }] },
  sourceTerms: { source: '示例数据源', terms: '示例条款', note: '仅整理元数据' },
  versionHistory: [{ version: '示例版本', date: '2026-01-01', note: '示例记录' }],
} as Recipe

const demoBeta: Recipe = {
  slug: 'demo-beta',
  name: '示例配方乙',
  belongsTo: 'demo-group 示例分组',
  summary: '示例摘要：第二条，用来验列表分组。',
  status: 'live',
  goal: '示例目标：第二条配方。',
  steps: ['步骤一：示例'],
  slots: { source: '输入数据源', compute: '计算环境', output: '输出载体' },
  deployment: { source: '示例站点', compute: '本机', output: '示例 JSON' },
  acceptance: [{ id: 'demo-only', standard: '示例标准', check: '示例判法', evidence: '示例证据' }],
} as Recipe

export const recipesFixture: Content = {
  version: 1,
  recipes: [demoAlpha, demoBeta],
}
