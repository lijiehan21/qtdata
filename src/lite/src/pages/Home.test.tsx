import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AuthProvider } from 'react-quanttide-auth'
import { AppRoutes } from '../App'
import { resetContentForTest, setContentForTest } from '../services/content'
import { ClaimProvider } from '../services/claimContext'
import { recipesFixture } from '../test/content'

// 认领名单与身份都走后端：这里只桩住这两类请求，内容走真实夹具
function stubFetch(claims: unknown[] = []) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) => {
      const path = String(url)
      if (path.endsWith('/userinfo')) {
        return { ok: true, status: 200, json: async () => ({ sub: 'sub-1', username: 'u' }) }
      }
      if (path.includes('/recipe-claims')) {
        return { ok: true, status: 200, json: async () => ({ claims }) }
      }
      throw new Error(`未预期的请求：${path}`)
    }),
  )
}

function renderAt(path: string) {
  return render(
    <AuthProvider>
      <MemoryRouter initialEntries={[path]}>
        <ClaimProvider>
          <AppRoutes />
        </ClaimProvider>
      </MemoryRouter>
    </AuthProvider>,
  )
}

beforeEach(() => {
  localStorage.clear()
  resetContentForTest()
  setContentForTest(recipesFixture)
  stubFetch()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('数据 recipes lite', () => {
  it('首页是 recipes 列表，按 belongsTo 分成打包单元', () => {
    renderAt('/')

    expect(screen.getByRole('heading', { level: 1, name: '配方' })).toBeInTheDocument()
    const link = screen.getByRole('link', { name: /示例配方甲/ })
    expect(link).toHaveAttribute('href', '/recipes/demo-alpha')
  })

  it('配方详情给出目标、步骤与验收标准', () => {
    renderAt('/recipes/demo-alpha')

    // 路由键不上页面：访客看的是配方名与所属分组，不是内部 slug
    expect(screen.queryByText('recipes/demo-alpha')).toBeNull()
    expect(screen.getByText('demo-group 示例分组')).toBeInTheDocument()

    // 步骤只数「步骤」那一节：验收标准也是列表，别混在一起数
    expect(screen.getByRole('heading', { level: 2, name: '目标' })).toBeInTheDocument()
    const steps = screen.getByRole('heading', { level: 2, name: '步骤' }).parentElement!
    expect(steps.querySelectorAll('li')).toHaveLength(3)
    expect(steps.querySelector('li')).toHaveTextContent(/步骤一/)

    const acceptance = screen.getByRole('heading', { level: 2, name: '验收标准' }).parentElement!
    expect(acceptance.querySelectorAll('li').length).toBeGreaterThanOrEqual(2)
    expect(acceptance).toHaveTextContent(/怎么判/)
    // 验收标准只讲怎么判与留什么证：结论在数据云那边，页面不给勾选
    expect(acceptance.querySelectorAll('input')).toHaveLength(0)
  })

  it('契约 v2 的交付证据可见，验收项标注语义检查', () => {
    renderAt('/recipes/demo-alpha')

    const evidence = screen.getByRole('heading', { level: 2, name: '交付证据' }).parentElement!
    expect(evidence).toHaveTextContent('示例快照')
    expect(evidence).toHaveTextContent('示例执行记录')
    expect(evidence).toHaveTextContent('示例数据源')
    expect(screen.getByText(/语义检查/)).toBeInTheDocument()
  })

  it('认领入口不在 lite：未认领时不给表单，也不给按钮', () => {
    renderAt('/recipes/demo-alpha')

    expect(screen.queryByRole('heading', { level: 2, name: '本单接入' })).toBeNull()
    expect(document.querySelectorAll('form, input')).toHaveLength(0)
    expect(screen.queryByRole('button', { name: /认领/ })).toBeNull()
  })

  it('未知配方回首页', () => {
    renderAt('/recipes/nope')

    expect(screen.getByRole('heading', { level: 1, name: '配方' })).toBeInTheDocument()
  })
})
