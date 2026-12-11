import './App.css'

const audiences = [
  {
    who: '高校经管专业的教师与研究生。',
    what: '将问卷与面板原始数据处理为可直接用于论文分析的数据集。',
  },
  {
    who: '生物科技等高新科技企业的数据与研发团队。',
    what: '从非结构化材料中提取结构化字段，用于知识库构建与模型训练。',
  },
]

const highlights = [
  {
    name: '标准化交付单元',
    description: '数据配方写明来源、交付列、步骤与验收标准，并附输入快照、执行记录、样例数据、数据源条款与版本历史。',
  },
  {
    name: '可复现与溯源',
    description: '同一份输入快照与配方重跑得到同一份结果；字段可追到来源与处理步骤。验收覆盖结构检查与语义检查。',
  },
]

const modes: {
  name: string
  description: string
  link?: { text: string; href: string }
}[] = [
  {
    name: '标准',
    description: '按平台上的现成配方执行，报价按配方计。配方附样例数据与执行记录。',
    link: { text: '看现成配方与执行记录', href: 'https://lite.data.quanttide.com' },
  },
  {
    name: '定制',
    description: '在现有配方基础上组合，或为新需求制作新配方，交付标准与标准模式一致。',
  },
]

export default function App() {
  return (
    <main className="app">
      <section className="hero">
        <h1>量潮数据</h1>
        <p className="tagline">通过平台提供数据处理服务</p>
        <p className="intro">
          面向经管研究者与高新科技企业，把原始数据加工成可直接用于分析的数据集。
        </p>
        <a className="primaryAction" href="mailto:data@quanttide.com">
          描述你的需求
        </a>
      </section>

      <section className="block">
        <h2>服务对象</h2>
        <div className="cardGrid">
          {audiences.map((item) => (
            <div key={item.who} className="card">
              <p className="cardWho">{item.who}</p>
              <p className="cardText">{item.what}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="block">
        <h2>服务亮点</h2>
        <div className="cardGrid">
          {highlights.map((item) => (
            <div key={item.name} className="card">
              <h3>{item.name}</h3>
              <p className="cardText">{item.description}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="block">
        <h2>服务模式</h2>
        <div className="cardGrid">
          {modes.map((item) => (
            <div key={item.name} className="card">
              <h3>{item.name}</h3>
              <p className="cardText">{item.description}</p>
              {item.link && (
                <a className="cardLink" href={item.link.href} target="_blank" rel="noreferrer">
                  {item.link.text}
                </a>
              )}
            </div>
          ))}
        </div>
      </section>

      <footer className="footer">
        <p>
          邮件联系 <a href="mailto:data@quanttide.com">data@quanttide.com</a>，1 个工作日内回复。
        </p>
        <p>
          投诉邮箱 <a href="mailto:we@quanttide.com">we@quanttide.com</a>
        </p>
        <p className="note">
          2016 年以课题组形式承接数据项目，2018 年成立量潮科技；核心团队在浙江理工大学计算机系承担专业课教学。
        </p>
      </footer>
    </main>
  )
}
