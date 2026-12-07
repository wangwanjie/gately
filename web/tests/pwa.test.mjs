// PWA 构建期 Service Worker 生成与安装引导判断的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { precacheFromIndex, renderServiceWorker } from '../src/pwa/swBuild.ts'
import { installGuide } from '../src/pwa/guide.ts'

test('precacheFromIndex 收集首屏 assets 资源并去重', () => {
  const html = `<!doctype html><html><head>
    <script src="./assets/locale-hint-abc.js"></script>
    <script type="module" crossorigin src="./assets/index-1234.js"></script>
    <link rel="modulepreload" crossorigin href="./assets/vue-5678.js">
    <link rel="stylesheet" crossorigin href="./assets/index-9abc.css">
    <link rel="icon" href="/favicon.svg" />
    <link rel="modulepreload" href="./assets/vue-5678.js">
  </head></html>`
  assert.deepEqual(precacheFromIndex(html), ['assets/locale-hint-abc.js', 'assets/index-1234.js', 'assets/vue-5678.js', 'assets/index-9abc.css'])
})

test('renderServiceWorker 填入版本号与预缓存清单，生成的脚本语法正确', () => {
  const template = readFileSync(resolve(import.meta.dirname, '../pwa/sw.js'), 'utf8')
  const out = renderServiceWorker(template, 'v1', ['assets/a.js', 'favicon.svg'])
  assert.match(out, /const VERSION = "v1"/)
  assert.match(out, /const PRECACHE = \["assets\/a\.js","favicon\.svg"\]/)
  assert.doesNotMatch(out, /__GATELY_SW_/)
  // 只做语法检查，不执行
  assert.doesNotThrow(() => new Function(out))
  assert.throws(() => renderServiceWorker('const x = 1', 'v1', []))
})

const chromeAndroid = 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36'
const iphone = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1'
const macSafari = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15'
const macChrome = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
const winFirefox = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0'
const androidFirefox = 'Mozilla/5.0 (Android 14; Mobile; rv:133.0) Gecko/133.0 Firefox/133.0'

function env(userAgent, extra = {}) {
  return { secure: true, canPrompt: false, userAgent, platform: '', maxTouchPoints: 0, ...extra }
}

test('installGuide 按浏览器环境给出安装引导', () => {
  // HTTP 访问时任何浏览器都不能安装
  assert.equal(installGuide(env(chromeAndroid, { secure: false, canPrompt: true })), 'insecure')
  assert.equal(installGuide(env(chromeAndroid, { canPrompt: true })), 'prompt')
  assert.equal(installGuide(env(chromeAndroid)), 'menu')
  assert.equal(installGuide(env(iphone)), 'ios')
  // iPadOS 以桌面 Safari 身份访问
  assert.equal(installGuide(env(macSafari, { platform: 'MacIntel', maxTouchPoints: 5 })), 'ios')
  assert.equal(installGuide(env(macSafari, { platform: 'MacIntel' })), 'macSafari')
  assert.equal(installGuide(env(macChrome, { platform: 'MacIntel' })), 'menu')
  assert.equal(installGuide(env(winFirefox)), 'unsupported')
  assert.equal(installGuide(env(androidFirefox)), 'menu')
})
