import { Link, Navigate, useParams } from 'react-router-dom'
import { getRecipe } from '../services/content'
import { useClaims } from '../services/claimContextValue'

// 配方详情：槽位与产品分开——槽位固定三个，产品写在「本单接入」；
// 验收标准带「怎么判」与「留什么证据」，换客户只改本单接入那一段。
// 认领不在本端做：这里只读认领结果，填写入口在观测面（studio）。
export default function RecipeDetail() {
  const { slug } = useParams()
  const { claimOf } = useClaims()

  const recipe = slug ? getRecipe(slug) : undefined
  if (!recipe) return <Navigate to="/" replace />

  const row = claimOf(recipe.slug)
  const status = row ? '已认领' : '未认领'
  const evidence = recipe.execution || recipe.sample || recipe.sourceTerms || recipe.versionHistory

  return (
    <section className="liteCard">
      <Link to="/" className="liteBack">
        ← Recipes
      </Link>
      <p className="liteItemTag">{recipe.belongsTo}</p>
      <h1>{recipe.name}</h1>
      <p>{recipe.summary}</p>
      <div className="liteBadge">{status}</div>
      {recipe.goal && (
        <section className="liteSection">
          <h2>目标</h2>
          <p>{recipe.goal}</p>
        </section>
      )}
      {recipe.slots && row && (
        <section className="liteSection">
          <h2>本单接入</h2>
          <dl className="liteDeployment">
            <div>
              <dt>{recipe.slots.source}</dt>
              <dd>{row.source}</dd>
            </div>
            <div>
              <dt>{recipe.slots.compute}</dt>
              <dd>{row.compute}</dd>
            </div>
            <div>
              <dt>{recipe.slots.output}</dt>
              <dd>{row.output}</dd>
            </div>
          </dl>
          <p className="liteMarkBy">
            已认领：{row.org || '未填企业'} · 认领人 {row.username}
          </p>
        </section>
      )}
      {evidence && (
        <section className="liteSection">
          <h2>交付证据</h2>
          <dl className="liteDeployment">
            {recipe.execution && (
              <>
                <div><dt>输入快照</dt><dd>{recipe.execution.snapshot}</dd></div>
                <div><dt>执行环境</dt><dd>{recipe.execution.image}</dd></div>
                <div><dt>执行命令</dt><dd>{recipe.execution.command}</dd></div>
                <div><dt>执行记录</dt><dd>{recipe.execution.log}</dd></div>
              </>
            )}
            {recipe.sample && (
              <div>
                <dt>样例数据</dt>
                <dd>
                  {recipe.sample.rows} 行 · {recipe.sample.columns.join('、')}
                  {recipe.sample.preview.length > 0 && ` · ${JSON.stringify(recipe.sample.preview)}`}
                </dd>
              </div>
            )}
            {recipe.sourceTerms && (
              <div>
                <dt>数据源条款</dt>
                <dd>{recipe.sourceTerms.source} · {recipe.sourceTerms.terms} · {recipe.sourceTerms.note}</dd>
              </div>
            )}
            {recipe.versionHistory?.map((v) => (
              <div key={`${v.version}-${v.date}`}>
                <dt>{v.date}</dt>
                <dd>{v.version} · {v.note}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
      <section className="liteSection">
        <h2>步骤</h2>
        <ol className="liteSteps">
          {recipe.steps.map((step) => (
            <li key={step}>{step}</li>
          ))}
        </ol>
      </section>
      {recipe.acceptance && recipe.acceptance.length > 0 && (
        <section className="liteSection">
          <h2>验收标准</h2>
          <ul className="liteCheckList">
            {recipe.acceptance.map((item) => (
              <li key={item.id} className="liteCheck">
                <p>{item.standard}</p>
                <p className="liteMarkBy">{item.kind === 'semantic' ? '语义检查' : '结构检查'} · 怎么判：{item.check}</p>
                <p className="liteMarkBy">留证据：{item.evidence}</p>
              </li>
            ))}
          </ul>
        </section>
      )}
    </section>
  )
}
