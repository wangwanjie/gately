// 全局服务器名称的桌面端 + 移动端 UI 与接口验收。
//
// 用法：PW=<playwright-core 目录> node tools/ui-e2e/servername.mjs
//   PW   playwright-core 所在的 node_modules 路径（含 index.mjs），默认取环境变量 PLAYWRIGHT_CORE
//   BIN  已构建的 gately 二进制，默认现场 go build 到临时目录
// 脚本自己拉起后端（临时配置目录，预置旧版通知中心的 serverName 以验证迁移）、vite 开发服务器与
// 一个本地 ntfy 模拟服务（接收测试通知，校验标题里的服务器名称），结束后全部清理。
import { spawn, execFileSync } from 'node:child_process'
import fs from 'node:fs'
import http from 'node:http'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..')
const PW = process.env.PW || process.env.PLAYWRIGHT_CORE
if (!PW) {
  console.error('请用 PW=<playwright-core 目录> 指定 playwright-core')
  process.exit(2)
}
const { chromium } = await import(path.join(PW, 'index.mjs'))

const API_PORT = 16992
const WEB_PORT = 5176
const MOCK_PORT = 16993
const API = `http://127.0.0.1:${API_PORT}`
const WEB = `http://localhost:${WEB_PORT}`
const ADMIN_PW = 'Xk9#mQ2vLp7zRt41'
const RO_USER = 'viewer'
const RO_PW = 'Rv7$nT3wQz9kLm52'
const LEGACY_NAME = '旧通知名'

const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'gately-sn-e2e-'))
const confDir = path.join(tmp, 'conf')
fs.mkdirSync(confDir)
fs.writeFileSync(path.join(confDir, 'notify.json'), JSON.stringify({ settings: { proxy: '', serverName: LEGACY_NAME }, channels: [], rules: [] }))

const children = []
function cleanup() {
  for (const c of children) {
    try {
      c.kill('SIGTERM')
    } catch {
      /* 已退出 */
    }
  }
  fs.rmSync(tmp, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 })
}
process.on('exit', cleanup)
process.on('SIGINT', () => process.exit(130))

let passed = 0
const failures = []
async function check(name, fn) {
  try {
    await fn()
    passed++
    console.log(`  ok   ${name}`)
  } catch (e) {
    failures.push(`${name}: ${e.message}`)
    console.log(`  FAIL ${name}: ${e.message}`)
  }
}
function eq(got, want, what = '') {
  if (got !== want) {
    throw new Error(`${what} 期望 ${JSON.stringify(want)}，实际 ${JSON.stringify(got)}`)
  }
}
function ok(cond, what) {
  if (!cond) {
    throw new Error(what)
  }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function waitFor(url, tries = 60) {
  for (let i = 0; i < tries; i++) {
    try {
      const r = await fetch(url)
      if (r.status < 500) {
        return
      }
    } catch {
      /* 继续等待 */
    }
    await sleep(500)
  }
  throw new Error(`等待 ${url} 超时`)
}

// ---- 拉起环境 ----
let bin = process.env.BIN
if (!bin) {
  bin = path.join(tmp, 'gately')
  execFileSync('go', ['build', '-o', bin, './cmd/gately'], { cwd: ROOT, stdio: 'inherit' })
}
const backend = spawn(bin, ['-c', confDir, '-listen', `:${API_PORT}`], { stdio: 'ignore' })
children.push(backend)
const vite = spawn('npx', ['vite', '--port', String(WEB_PORT), '--strictPort'], {
  cwd: path.join(ROOT, 'web'),
  env: { ...process.env, GATELY_API: API },
  stdio: 'ignore',
})
children.push(vite)

// 本地 ntfy 模拟：记录收到的 Title 头
const received = []
const mock = http.createServer((req, res) => {
  received.push({ url: req.url, title: req.headers.title || '' })
  req.resume()
  res.end('ok')
})
await new Promise((r) => mock.listen(MOCK_PORT, '127.0.0.1', r))
children.push({ kill: () => mock.close() })

await waitFor(`${API}/api/login`)
await waitFor(WEB)

// 解码 RFC 2047 Q 编码的标题
function decodeQ(s) {
  const m = s.match(/^=\?utf-8\?q\?(.*)\?=$/i)
  if (!m) {
    return s
  }
  const bytes = []
  const body = m[1].replace(/_/g, ' ')
  for (let i = 0; i < body.length; i++) {
    if (body[i] === '=') {
      bytes.push(parseInt(body.slice(i + 1, i + 3), 16))
      i += 2
    } else {
      bytes.push(body.charCodeAt(i))
    }
  }
  return Buffer.from(bytes).toString('utf-8')
}

// ---- 接口封装（带会话 Cookie 与同源 Origin） ----
async function login(user, pass) {
  const r = await fetch(`${API}/api/login`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: user, password: pass }) })
  if (!r.ok) {
    throw new Error(`登录失败 ${r.status}`)
  }
  const cookie = (r.headers.getSetCookie?.() ?? []).map((c) => c.split(';')[0]).join('; ')
  return async (method, p, body) => {
    const res = await fetch(`${API}${p}`, { method, headers: { 'Content-Type': 'application/json', Origin: API, Cookie: cookie }, body: body === undefined ? undefined : JSON.stringify(body) })
    const text = await res.text()
    let json
    try {
      json = JSON.parse(text)
    } catch {
      json = text
    }
    return { status: res.status, json, headers: res.headers }
  }
}

// 初始密码是默认密码，管理界面会强制改密：先改掉，再创建只读账号
let admin = await login('admin', 'gately.cn')
let r = await admin('PUT', '/api/account', { oldPassword: 'gately.cn', newPassword: ADMIN_PW, username: 'admin' })
eq(r.status, 200, '修改默认密码')
admin = await login('admin', ADMIN_PW)
r = await admin('POST', '/api/account/users', { username: RO_USER, password: RO_PW })
eq(r.status, 200, '创建只读账号')

const status = async () => (await admin('GET', '/api/status')).json
const hostname = (await (await admin('GET', '/api/system/info')).json).hostname
ok(hostname, '系统信息应有主机名')

// ================= 接口用例 =================
console.log('\n[接口]')
await check('旧通知名迁移为全局名称', async () => {
  const s = await status()
  eq(s.customServerName, LEGACY_NAME, 'customServerName')
  eq(s.serverName, LEGACY_NAME, 'serverName')
  ok(!fs.readFileSync(path.join(confDir, 'notify.json'), 'utf8').includes('serverName'), 'notify.json 应已清掉旧字段')
})
await check('system/info 同时返回主机名与自定义名称', async () => {
  const i = (await admin('GET', '/api/system/info')).json
  eq(i.hostname, hostname, 'hostname')
  eq(i.serverName, LEGACY_NAME, 'serverName')
  eq(i.customServerName, LEGACY_NAME, 'customServerName')
})
await check('设置名称并去掉首尾空白', async () => {
  r = await admin('PUT', '/api/system/server-name', { serverName: '  E2E Host  ' })
  eq(r.status, 200, '状态码')
  eq((await status()).customServerName, 'E2E Host', 'customServerName')
})
await check('留空恢复主机名', async () => {
  r = await admin('PUT', '/api/system/server-name', { serverName: '' })
  eq(r.status, 200, '状态码')
  const s = await status()
  eq(s.customServerName, '', 'customServerName')
  eq(s.serverName, hostname, 'serverName')
})
await check('拒绝超长名称与控制字符', async () => {
  eq((await admin('PUT', '/api/system/server-name', { serverName: 'a'.repeat(65) })).status, 400, '65 个字符')
  eq((await admin('PUT', '/api/system/server-name', { serverName: 'a\r\nBcc: x@y.z' })).status, 400, '换行')
  eq((await admin('PUT', '/api/system/server-name', { serverName: 'a\u0000b' })).status, 400, '空字符')
  eq((await admin('PUT', '/api/system/server-name', { serverName: 'x', extra: 1 })).status, 400, '未知字段')
})
await check('64 个汉字按字符数计算可通过', async () => {
  r = await admin('PUT', '/api/system/server-name', { serverName: '名'.repeat(64) })
  eq(r.status, 200, '状态码')
})
await check('全局设置页的读写保留名称', async () => {
  await admin('PUT', '/api/system/server-name', { serverName: 'Keep Me' })
  const s = (await admin('GET', '/api/system/settings')).json
  eq(s.serverName, 'Keep Me', '读取')
  r = await admin('PUT', '/api/system/settings', s)
  eq(r.status, 200, '整体保存')
  eq((await status()).customServerName, 'Keep Me', '整体保存后')
  s.serverName = 'a\nb'
  eq((await admin('PUT', '/api/system/settings', s)).status, 400, '整体保存含换行')
})
await check('只读账号不能修改名称但能读取', async () => {
  const ro = await login(RO_USER, RO_PW)
  eq((await ro('PUT', '/api/system/server-name', { serverName: 'hack' })).status, 403, '只读修改')
  eq((await ro('GET', '/api/status')).json.serverName, 'Keep Me', '只读读取')
  eq((await status()).customServerName, 'Keep Me', '名称未被改动')
})
await check('通知设置不再含服务器名称', async () => {
  const s = (await admin('GET', '/api/notify/settings')).json
  ok(!('serverName' in s) && !('hostname' in s), '通知设置不应再返回 serverName/hostname')
  eq((await admin('PUT', '/api/notify/settings', { proxy: '', serverName: 'x' })).status, 400, '提交旧字段')
  eq((await admin('PUT', '/api/notify/settings', { proxy: '' })).status, 200, '正常保存')
})
await check('测试通知标题带全局名称', async () => {
  r = await admin('POST', '/api/notify/channels', { name: 'mock', enable: true, kind: 'ntfy', url: `http://127.0.0.1:${MOCK_PORT}`, target: 'e2e' })
  eq(r.status, 200, '创建渠道')
  const key = r.json.key
  ok(key, '渠道应有 key')
  received.length = 0
  r = await admin('POST', `/api/notify/channels/${key}/test`)
  eq(r.status, 200, '测试通知')
  await sleep(500)
  ok(received.length >= 1, '模拟服务应收到通知')
  ok(decodeQ(received.at(-1).title).startsWith('[Gately · Keep Me] '), `标题应带全局名称，实际 ${decodeQ(received.at(-1).title)}`)
  // 改名后立即生效
  await admin('PUT', '/api/system/server-name', { serverName: '' })
  received.length = 0
  await admin('POST', `/api/notify/channels/${key}/test`)
  await sleep(500)
  ok(decodeQ(received.at(-1).title).startsWith(`[Gately · ${hostname}] `), `留空后应回退主机名，实际 ${decodeQ(received.at(-1).title)}`)
})
await check('备份标识随全局名称变化', async () => {
  await admin('PUT', '/api/system/server-name', { serverName: 'E2E Host_1' })
  eq((await admin('GET', '/api/backup/settings')).json.effectiveName, 'e2e-host-1', '规范化标识')
  r = await admin('GET', '/api/system/backup')
  ok((r.headers.get('content-disposition') || '').includes('gately-backup-e2e-host-1-'), `手动导出文件名应带标识: ${r.headers.get('content-disposition')}`)
  await admin('PUT', '/api/system/server-name', { serverName: '家里服务器' })
  const label = (await admin('GET', '/api/backup/settings')).json.effectiveName
  ok(label && /^[a-z0-9.-]+$/.test(label), `纯中文名称应回退到可用的主机名标识: ${label}`)
  eq((await admin('PUT', '/api/backup/settings', { ...(await admin('GET', '/api/backup/settings')).json, serverName: 'x' })).status, 400, '备份设置不再接受 serverName')
})
await admin('PUT', '/api/system/server-name', { serverName: LEGACY_NAME })

// ================= UI 用例（桌面 + 移动） =================
const profiles = [
  { name: '桌面', viewport: { width: 1280, height: 800 }, mobile: false },
  { name: '移动', viewport: { width: 375, height: 812 }, mobile: true, isMobile: true, hasTouch: true },
]
const browser = await chromium.launch()

async function newPage(profile, user, pass, locale = 'en') {
  const ctx = await browser.newContext({ viewport: profile.viewport, isMobile: profile.isMobile, hasTouch: profile.hasTouch, locale })
  await ctx.addInitScript((l) => localStorage.setItem('gately.locale', l), locale)
  const page = await ctx.newPage()
  await page.goto(WEB)
  await page.locator('input[type=password]').first().waitFor()
  const inputs = page.locator('input:not([type=password]):not([type=hidden])')
  await inputs.first().fill(user)
  const pw = page.locator('input[type=password]').first()
  await pw.fill(pass)
  await pw.press('Enter')
  await page.locator('.hero-name').waitFor({ timeout: 15000 })
  return { ctx, page }
}
const noOverflow = async (page) => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)

for (const profile of profiles) {
  console.log(`\n[UI · ${profile.name} ${profile.viewport.width}x${profile.viewport.height}]`)
  await admin('PUT', '/api/system/server-name', { serverName: LEGACY_NAME })
  const { ctx, page } = await newPage(profile, 'admin', ADMIN_PW)
  const heroName = page.locator('.hero-name > span').first()
  const nameOf = async () => (await heroName.innerText()).trim()
  const editBtn = page.locator('.name-edit')
  const input = page.locator('.name-input input')

  await check('显示自定义名称且悬停提示主机名', async () => {
    eq(await nameOf(), LEGACY_NAME, '名称')
    ok((await heroName.getAttribute('title'))?.includes(hostname), '提示应含主机名')
  })
  await check('管理员可见编辑按钮且有无障碍标签', async () => {
    await editBtn.waitFor()
    ok((await editBtn.getAttribute('aria-label')) === 'Edit server name (used by the overview, notifications, emails and backups; Webhook templates can use {server})', '标签文案')
  })
  await check('进入编辑：输入框带当前值、保存与取消按钮可见且不溢出', async () => {
    await editBtn.click()
    await input.waitFor()
    eq(await input.inputValue(), LEGACY_NAME, '输入框初值')
    for (const b of ['Save', 'Cancel']) {
      ok(await page.locator('.name-form button', { hasText: b }).isVisible(), `${b} 按钮可见`)
    }
    ok(await noOverflow(page), '编辑状态不应出现横向滚动')
    const box = await page.locator('.name-form').boundingBox()
    ok(box.x >= 0 && box.x + box.width <= profile.viewport.width + 1, `编辑区应在视口内: ${JSON.stringify(box)}`)
  })
  await check('Esc 取消不改名', async () => {
    await input.fill('临时名')
    await input.press('Escape')
    await heroName.waitFor()
    eq(await nameOf(), LEGACY_NAME, '名称')
    eq((await status()).customServerName, LEGACY_NAME, '后端')
  })
  await check('取消按钮不改名', async () => {
    await editBtn.click()
    await input.fill('临时名')
    await page.locator('.name-form button', { hasText: 'Cancel' }).click()
    eq(await nameOf(), LEGACY_NAME, '名称')
  })
  await check('输入超过 64 字符被截断', async () => {
    await editBtn.click()
    await input.fill('x'.repeat(80))
    eq((await input.inputValue()).length, 64, '输入框长度')
    await input.press('Escape')
  })
  await check('回车保存：提示已保存、名称更新、后端落盘', async () => {
    await editBtn.click()
    await input.fill(`ui-${profile.mobile ? 'mobile' : 'desktop'}`)
    await input.press('Enter')
    await input.waitFor({ state: 'hidden' })
    eq(await nameOf(), `ui-${profile.mobile ? 'mobile' : 'desktop'}`, '名称')
    eq((await status()).customServerName, `ui-${profile.mobile ? 'mobile' : 'desktop'}`, '后端')
  })
  await check('保存按钮保存首尾带空白的名称并去空白', async () => {
    await editBtn.click()
    await input.fill('  点击保存  ')
    await page.locator('.name-form button', { hasText: 'Save' }).click()
    await input.waitFor({ state: 'hidden' })
    eq(await nameOf(), '点击保存', '名称')
  })
  await check('刷新后保持', async () => {
    await page.reload()
    await page.locator('.hero-name').waitFor()
    eq(await nameOf(), '点击保存', '名称')
    ok(await noOverflow(page), '页面不应横向溢出')
  })
  await check('长名称不撑破布局', async () => {
    const long = '很长的服务器名称'.repeat(8)
    await editBtn.click()
    await input.fill(long)
    await input.press('Enter')
    await input.waitFor({ state: 'hidden' })
    await sleep(300)
    ok(await noOverflow(page), '长名称不应横向溢出')
    const box = await page.locator('.hero').boundingBox()
    ok(box.x + box.width <= profile.viewport.width + 1, 'hero 卡片应在视口内')
  })
  await check('留空保存回退主机名且不再有主机名提示', async () => {
    await editBtn.click()
    await input.fill('')
    await input.press('Enter')
    await input.waitFor({ state: 'hidden' })
    eq(await nameOf(), hostname, '名称')
    ok(!(await heroName.getAttribute('title')), '未自定义时不应有提示')
    eq((await status()).customServerName, '', '后端')
  })
  await check('后端拒绝时提示错误且仍停留在编辑态', async () => {
    await editBtn.click()
    // 输入框 maxlength 拦住了前端输入，借助临时改写请求体模拟服务端校验失败
    await page.route('**/api/system/server-name', async (route) => {
      const req = route.request()
      await route.continue({ postData: JSON.stringify({ serverName: 'a\nb' }), headers: { ...req.headers(), 'content-type': 'application/json' } })
    })
    await input.fill('abc')
    await input.press('Enter')
    await page.locator('.el-message--error').first().waitFor()
    ok(await input.isVisible(), '失败后应仍在编辑态')
    await page.unroute('**/api/system/server-name')
    await input.press('Escape')
  })
  await check('通知设置对话框没有服务器名称字段', async () => {
    await page.goto(`${WEB}/#/notify`)
    await page.getByRole('button', { name: 'Notification settings' }).click()
    const dlg = page.locator('.el-dialog:visible', { hasText: 'Notification settings' })
    await dlg.waitFor()
    const text = await dlg.innerText()
    ok(!/server name/i.test(text), '不应再出现服务器名称字段')
    ok(/proxy/i.test(text), '代理字段仍应存在')
    ok(await noOverflow(page), '对话框不应横向溢出')
    await page.keyboard.press('Escape')
  })
  await check('备份页只读展示服务器标识', async () => {
    await admin('PUT', '/api/system/server-name', { serverName: 'Label Check' })
    await page.goto(`${WEB}/#/settings?tab=backup`)
    const item = page.locator('.el-form-item', { hasText: 'Server label' })
    await item.waitFor()
    // 设置异步加载，轮询等待标识出现
    let text = ''
    for (let i = 0; i < 20 && !text.includes('label-check'); i++) {
      await sleep(250)
      text = await item.innerText()
    }
    ok(text.includes('label-check'), `应显示规范化后的标识，实际 ${JSON.stringify(text)}`)
    eq(await item.locator('input').count(), 0, '不应有输入框')
    ok(await noOverflow(page), '备份页不应横向溢出')
  })
  await ctx.close()

  await check('只读账号看不到编辑按钮', async () => {
    const ro = await newPage(profile, RO_USER, RO_PW)
    eq(await ro.page.locator('.name-edit').count(), 0, '编辑按钮数量')
    ok((await ro.page.locator('.hero-name > span').first().innerText()).trim().length > 0, '仍应显示名称')
    await ro.ctx.close()
  })
}

// 全部 10 种语言：编辑按钮的标签与主机名提示都已翻译，不会露出键名
console.log('\n[UI · 多语言]')
const locales = ['zh-CN', 'zh-TW', 'en', 'ja', 'ko', 'de', 'es', 'fr', 'ru', 'pt-BR']
await admin('PUT', '/api/system/server-name', { serverName: 'i18n-check' })
for (const loc of locales) {
  await check(`${loc} 文案已翻译`, async () => {
    const { ctx, page } = await newPage(profiles[0], 'admin', ADMIN_PW, loc)
    const label = (await page.locator('.name-edit').getAttribute('aria-label')) || ''
    ok(label.length > 8 && !label.startsWith('overview.'), `编辑按钮标签异常: ${label}`)
    ok(label.includes('{server}') || label.includes('server'), `标签应保留 {server} 变量说明: ${label}`)
    const title = (await page.locator('.hero-name > span').first().getAttribute('title')) || ''
    ok(title.includes(hostname) && !title.startsWith('overview.'), `主机名提示异常: ${title}`)
    await ctx.close()
  })
}

await browser.close()
console.log(`\n通过 ${passed} 项，失败 ${failures.length} 项`)
if (failures.length) {
  console.log(failures.map((f) => ` - ${f}`).join('\n'))
  process.exit(1)
}
