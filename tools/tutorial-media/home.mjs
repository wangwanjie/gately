// 官网首页截图：10 种界面语言各 8 张静态图与 1 张拓扑动图，输出 website/public/shots/<语言>/。
// 用法：node home.mjs <语言> [ui-ssl,guard,…]（可同时运行几种语言；第二个参数只重拍这些模块页）；需要先按 README 启动本地只读演示实例。
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { open, go } from './lib.mjs'
import { english } from './demo-en.mjs'

const locale = process.argv[2]
const only = process.argv[3]?.split(',')
if (!locale) {
  console.error('用法：node home.mjs <语言>')
  process.exit(1)
}
const out = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../website/public/shots', locale)
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), `home-${locale}-`))
fs.mkdirSync(out, { recursive: true })

async function start(options) {
  const session = await open({ locale, ...options })
  if (!locale.startsWith('zh')) {
    await english(session.page)
  }
  return session
}

async function save(page, name, width, height) {
  const png = path.join(tmp, `${name}.png`)
  await page.screenshot({ path: png })
  execFileSync('cwebp', ['-quiet', '-q', '80', '-resize', String(width), String(height), png, '-o', path.join(out, `${name}.webp`)])
}

const desktop = await start({ width: 1440, height: 900 })
const page = desktop.page
for (const [name, route] of [['ui-overview', 'overview'], ['ui-web', 'web'], ['ui-ddns', 'ddns'], ['ui-ssl', 'ssl'], ['guard', 'guard'], ['api-docs', 'api-docs']]) {
  if (only && !only.includes(name)) {
    continue
  }
  await go(page, route)
  await save(page, name, 1600, 1000)
}
if (only) {
  await desktop.browser.close()
  fs.rmSync(tmp, { recursive: true, force: true })
  process.exit(0)
}
// 配置历史：选中 Web 服务配置并打开第一条的对比
await go(page, 'logs/history')
await page.locator('.el-select').first().click()
await page.locator('.el-select-dropdown__item', { hasText: 'webservice.json' }).first().click()
await page.waitForTimeout(800)
await page.locator('tbody tr').first().locator('button').nth(1).click()
await page.waitForTimeout(1200)
await save(page, 'config-history', 1600, 1000)

// 拓扑动图：连线动画 1.6 秒一个循环，逐帧设定动画时间后截图，首尾无缝；依次展示树形、径向、桑基三种布局
await go(page, 'web/topology')
await page.waitForTimeout(2500)
const args = ['-loop', '0', '-lossy', '-q', '62', '-m', '4']
const FRAMES = 16
for (const layout of [0, 2, 3]) {
  if (layout > 0) {
    await page.locator('button:has(.btn-caret)').nth(1).click()
    await page.waitForTimeout(400)
    await page.locator('.topo-layout-menu .el-dropdown-menu__item').nth(layout).click()
    await page.waitForTimeout(1500)
  }
  await page.mouse.move(5, 5)
  await page.waitForTimeout(400)
  const files = []
  for (let i = 0; i < FRAMES; i++) {
    await page.evaluate((ms) => {
      for (const a of document.getAnimations()) {
        a.pause()
        a.currentTime = ms
      }
    }, i * 100)
    const png = path.join(tmp, `t${layout}-${i}.png`)
    await page.screenshot({ path: png })
    execFileSync('sips', ['-z', '625', '1000', png], { stdio: 'ignore' })
    files.push(png)
  }
  await page.evaluate(() => document.getAnimations().forEach((a) => a.play()))
  for (const f of [...files, ...files]) {
    args.push('-d', '100', f)
  }
}
execFileSync('img2webp', [...args, '-o', path.join(out, 'topology.webp')])
await desktop.browser.close()

const phone = await start({ mobile: true, width: 390, height: 844 })
await go(phone.page, 'overview')
await save(phone.page, 'mobile', 780, 1688)
await phone.browser.close()
fs.rmSync(tmp, { recursive: true, force: true })
console.log('已生成', out)
