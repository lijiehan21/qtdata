# Changelog

## 待发布

### 新增

- 配方详情按契约 v2 展示样例数据、执行记录、数据源条款与版本历史；验收项标注结构检查或语义检查
- 模型与测试夹具同步补齐 v2 字段；字段缺省时按 v1 形状降级渲染

## [0.1.6] - 2026-12-10

### 变更

- 首页标题 `Recipes` 改为「配方」，品牌「量潮数据 Lite」去掉版本词 Lite，页面描述与标题同步
- 配方详情不再印 `recipes/{slug}`：路由键是内部标识，访客只看配方名与所属分组
- 内容装载 503 按「内容暂时不可用」提示，502/504 按「连不上」提示——503 是持久层没有这份内容，不是冷启动
- 删掉认领写路径（`claim()` / `claimRecipe`）：表单入口已撤，写接口无人调用
- 删掉首页导语「quanttide-data 领域积累的数据配方，按打包单元上架；点进去看步骤。」：概念词与浏览动作讲给内部人听，客户只认名字与一句说明
- 去掉认领表单入口：配方详情不再有「企业名 / 本单接入」四项输入与认领按钮，本单接入只在已认领时按三槽位只读展示；填写入口归观测面

## [0.1.5] - 2026-12-10

### 变更

- 认领接口调用路径改新：`/api/v1/qtdata/recipe-claims` → `/recipe-claims`（provider 去掉前缀后的路径）；base 不变，仍是 `https://api.quanttide.com/qtdata`

## [0.1.4] - 2026-12-10

### Fixed

- 登录失败不再回显服务端英文原文（`error_description`、`Failed to fetch` 这类直接上界面）：非 401、非网关唤醒的错误统一显示「登录失败，请稍后重试」；401 仍是「账号或密码错误」，502/503/504 仍是唤醒提示，原文留在网络面板

### Changed

- Lite 侧验收标准改为**只读**：显示「通过 / 不通过 · 验证方 · 时间 · 证据」，未认领时提示「认领后由量潮数据云验证」，不提供人工勾选；新增认领表单（填本单三个槽位）与「我的」名单
- Lite 端同步收口：验收标准只展示「怎么判 / 留什么证据」，不再展示判定结论与验证进度徽标；认领保留
- Lite 配方详情按「目标 / 本单接入 / 步骤 / 验收标准」四段渲染（字段缺省时按老形状降级），`models/recipe.ts` 同步补类型

## [0.1.3] - 2026-12-08

### Added

- 接入 qtdata-provider：新增 `services/content.ts`（装载 / 重试 / 版本闸门 / 按 slug 取配方）与 `components/ContentGate.tsx`（骨架 / 失败重试 / 504「内容服务正在唤醒」），`App.tsx` 把路由包进闸门
- `models/recipe.ts`：配方模型（slug / name / belongsTo / summary / status / steps），与 provider 载荷字段一致
- 测试：`services/content.test.ts`（7 例）、`components/ContentGate.test.tsx`（4 例）；夹具 `src/test/content.ts` 直接 import provider 的 `recipes.json`，内容变更时断言随 provider 一起更新

### Changed

- `Home` 与 `RecipeDetail` 改函数取数（`allRecipes` / `getRecipe`），详情页不再写死 `market-management`
- 移除 `src/data/recipes.ts`：配方数据搬去 provider，本端只留壳
- `deploy-lite.yml` 注入 `VITE_QTDATA_API_BASE_URL`（repo var 指向 `https://api.quanttide.com/qtdata`）
- 登录态改用 `react-quanttide-auth@0.1.0-alpha.1`（`AuthProvider` + `useAuth`）：App 外壳包 Provider，「我的」页登录/账号信息/退出/重试全部走同一份登录态，页面不再自己持有 token 或调 `/userinfo`
- 核心包升 `quanttide-auth@0.1.0-alpha.5`：token 存储键统一为 `quanttide-auth-jwt`
- `services/auth.ts` 只剩类型与常量转发（不再自建服务层）
- 升 `quanttide-auth@0.1.0-alpha.6` / `react-quanttide-auth@0.1.0-alpha.2`（注册与报错本地化归包）

## [0.1.2] - 2026-12-08

### Changed

- 升 `quanttide-auth@0.1.0-alpha.4`：登录凭证错误统一提示「账号或密码错误」，不再显示服务端英文 OAuth 原文

## [0.1.1] - 2026-12-08

### Added

- 「我的」页接入量潮账号：未登录显登录表单，已登录显昵称/用户名/邮箱与退出登录；登录接入 npm 包 `quanttide-auth`（`AuthClient` 单例，唤醒重试包内处理），与 qtcloud-auth lite 同一套约定；顶栏加「我的」入口

### Changed

- 升 `quanttide-auth@0.1.0-alpha.3`：唤醒提示改用包提供的 `RetryInfo.hint` 与 `WAKING_HINT`，本地文案删除
- 升 `quanttide-auth@0.1.0-alpha.2`：登录遇网关 502/503/504 时显示「第 n/N 次重试」进度；服务端 401 原因不再被吞成 `HTTP 401`

## [0.1.0] - 2026-11-27

### Added

- 正式上架：去掉「研发中」状态标记；首页改聚合列表打包单元
- 麦肯锡营销案例方案落地实做：六步方案（可达性、UA 反爬、栏目定位、列表解析、主题筛选、详情元数据），状态转研发中
- 首个内容切片：获取麦肯锡官网的营销案例（market-management 营销管理，待分解）
- 初始化 lite 骨架（照 qtclass lite 惯例）：React 19 + Vite 外壳与路由、冒烟测试、README/ROADMAP、deploy-lite 工作流（桶 `qtdata-lite`、域名 `lite.data.quanttide.com`）；首个内容切片待定
