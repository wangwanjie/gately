// 全局搜索（命令面板）纯函数测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { certEntries, ddnsEntries, forwardEntries, isSubsequence, moveIndex, recordName, score, search, siteEntries } from '../src/palette.ts'
import { featureTarget, pageKeywords, settingsFeatures, settingsTabs } from '../src/paletteFeatures.ts'
import { isPaletteShortcut } from '../src/composables/usePalette.ts'

const page = (title, path, extra = {}) => ({ id: 'page:' + path, kind: 'page', title, sub: '', path, ...extra })

test('匹配不区分大小写，多个词都要命中', () => {
  const e = page('WebDAV 服务', '/files/webdav', { sub: '文件服务 · 文件共享' })
  assert.ok(score(e, 'webdav') > 0)
  assert.ok(score(e, 'WEBDAV 文件') > 0)
  assert.equal(score(e, 'webdav ftp'), 0)
  // 空查询全部匹配
  assert.ok(score(e, '  ') > 0)
})

test('标题开头匹配排在包含匹配之前，页面排在数据之前', () => {
  const entries = [
    { id: 'site:a', kind: 'site', title: 'tailnet.example.com', sub: '', path: '/web' },
    page('网络诊断', '/nettools', { keywords: 'nettools tail' }),
    page('My Tailscale', '/mesh/x'),
    page('Tailscale', '/mesh/tailscale'),
  ]
  // 页面在前：标题开头匹配 > 标题包含 > 关键词；数据排在页面之后
  assert.deepEqual(
    search(entries, 'tail').map((e) => e.id),
    ['page:/mesh/tailscale', 'page:/mesh/x', 'page:/nettools', 'site:a'],
  )
  // 空查询保持原顺序
  assert.deepEqual(
    search(entries, '').map((e) => e.id),
    ['page:/nettools', 'page:/mesh/x', 'page:/mesh/tailscale', 'site:a'],
  )
  // 每类最多 perKind 条
  const many = Array.from({ length: 20 }, (_, i) => ({ id: 'cert:' + i, kind: 'cert', title: `a${i}.com`, sub: '', path: '/ssl' }))
  assert.equal(search(many, 'a', 8).length, 8)
})

test('站点条目：第一个域名作标题，其余域名参与匹配，跳转带站点参数', () => {
  const r = siteEntries([
    { key: 'l1', name: 'HTTPS', port: 443, sites: [{ key: 's1', name: 'NAS', domains: ['nas.example.com', 'files.example.com'] }, { key: 's2', name: '只有名称', domains: [] }, { name: '无 key' }] },
    { key: 'l2', port: 80, sites: null },
  ])
  assert.equal(r.length, 2)
  assert.deepEqual(r[0], {
    id: 'site:l1/s1',
    kind: 'site',
    title: 'nas.example.com',
    sub: 'NAS · HTTPS :443',
    ownerKind: 'listener',
    owner: 'HTTPS :443',
    detail: 'NAS',
    path: '/web',
    query: { editListener: 'l1', editSite: 's1' },
    keywords: 'files.example.com',
  })
  assert.equal(r[1].title, '只有名称')
  assert.ok(score(r[0], 'files.example') > 0)
  assert.deepEqual(siteEntries(null), [])
})

test('端口转发、DDNS 与证书条目', () => {
  const f = forwardEntries([{ key: 'r1', name: 'NAS SSH', protocols: ['tcp'], listenPorts: '2222', targetAddresses: ['192.168.1.10'], targetPorts: '22' }, { name: '没有 key' }])
  assert.equal(f.length, 1)
  assert.equal(f[0].title, 'NAS SSH')
  assert.equal(f[0].sub, 'TCP 2222 → 192.168.1.10:22')
  assert.equal(f[0].path, '/portforward')
  // 按端口与目标地址也能搜到
  assert.ok(score(f[0], '2222') > 0)
  assert.ok(score(f[0], '192.168.1.10') > 0)

  assert.equal(recordName({ sub: '@', zone: 'example.com' }), 'example.com')
  assert.equal(recordName({ sub: '', zone: 'example.com' }), 'example.com')
  assert.equal(recordName({ sub: 'home', zone: 'example.com' }), 'home.example.com')
  const d = ddnsEntries([{ key: 't1', name: '阿里云', records: [{ key: 'a', sub: 'home', zone: 'example.com', type: 'AAAA' }, { sub: '', zone: '' }] }])
  assert.equal(d.length, 1)
  assert.equal(d[0].title, 'home.example.com')
  assert.equal(d[0].sub, '阿里云 · AAAA')

  const c = certEntries([
    { key: 'c1', remark: '泛域名', acme: { domains: ['example.com', '*.example.com'] } },
    { key: 'c2', remark: '', acme: { domains: null }, info: { domains: ['upload.example.org'] } },
    { key: 'c3', remark: '' },
    { key: 'c4', name: '家里 NAS', remark: 'nas-file', acme: { domains: ['nas.example.net'] } },
  ])
  // 显示名称优先于文件名展示，按文件名也能搜到
  assert.equal(c[3].sub, '家里 NAS')
  assert.ok(score(c[3], '家里') > 0)
  assert.ok(score(c[3], 'nas-file') > 0)
  assert.equal(c[0].title, 'example.com')
  assert.equal(c[0].sub, '泛域名 · +1')
  assert.deepEqual(c[0].query, { q: 'example.com' })
  assert.equal(c[1].title, 'upload.example.org')
  assert.equal(c[2].title, 'c3')
  assert.equal(c[2].query, undefined)
})

test('上下键循环选择', () => {
  assert.equal(moveIndex(0, 1, 3), 1)
  assert.equal(moveIndex(2, 1, 3), 0)
  assert.equal(moveIndex(0, -1, 3), 2)
  assert.equal(moveIndex(-1, 1, 3), 0)
  assert.equal(moveIndex(-1, -1, 3), 2)
  assert.equal(moveIndex(0, 1, 0), -1)
})

test('快捷键：⌘K 与 Ctrl+K，终端内只认 ⌘K', () => {
  const k = (o) => ({ key: 'k', metaKey: false, ctrlKey: false, altKey: false, shiftKey: false, ...o })
  assert.equal(isPaletteShortcut(k({ metaKey: true }), false), true)
  assert.equal(isPaletteShortcut(k({ ctrlKey: true }), false), true)
  assert.equal(isPaletteShortcut(k({ ctrlKey: true, key: 'K' }), false), true)
  assert.equal(isPaletteShortcut(k({ ctrlKey: true }), true), false)
  assert.equal(isPaletteShortcut(k({ metaKey: true }), true), true)
  assert.equal(isPaletteShortcut(k({}), false), false)
  assert.equal(isPaletteShortcut(k({ ctrlKey: true, shiftKey: true }), false), false)
  assert.equal(isPaletteShortcut(k({ ctrlKey: true, key: 'j' }), false), false)
})

// 用与界面相同的方式把功能项转成条目（标题直接用键名占位，同义词参与匹配）
const featureOf = (anchor) => {
  const f = settingsFeatures.find((x) => x.anchor === anchor)
  return { id: 'feature:' + anchor, kind: 'feature', title: f.titleKey.split('.').slice(-2, -1)[0], sub: '', ...featureTarget(f), keywords: f.keywords }
}

test('功能项：自动备份、passkey、安全入口等能通过同义词搜到', () => {
  const entries = settingsFeatures.map((f) => featureOf(f.anchor))
  const hit = (q) => search(entries, q).map((e) => e.id)
  assert.ok(hit('自动备份').includes('feature:sec-backupschedule'))
  assert.ok(hit('passkey').includes('feature:sec-passkey'))
  assert.ok(hit('指纹').includes('feature:sec-passkey'))
  assert.ok(hit('2fa').includes('feature:sec-twofactor'))
  assert.ok(hit('改密码').includes('feature:sec-account'))
  assert.ok(hit('时区').includes('feature:sec-timezone'))
  assert.ok(hit('自动回滚').includes('feature:sec-confirm'))
  assert.ok(hit('lucky 导入').includes('feature:sec-import'))
})

test('功能项锚点唯一且以 sec- 开头，位置合法', () => {
  const anchors = settingsFeatures.map((f) => f.anchor)
  assert.equal(new Set(anchors).size, anchors.length)
  for (const f of settingsFeatures) {
    assert.ok(f.anchor.startsWith('sec-'), f.anchor)
    // 设置页里的给出页签，其他页面里的给出路径，二者只能有一个
    assert.ok(!!f.tab !== !!f.path, f.anchor)
    if (f.tab) {
      assert.ok(settingsTabs.includes(f.tab), f.anchor)
    }
    assert.ok(f.titleKey && f.keywords, f.anchor)
  }
})

test('移出设置页的功能项跳到所在页面', () => {
  const at = (anchor) => featureTarget(settingsFeatures.find((f) => f.anchor === anchor))
  assert.deepEqual(at('sec-loglevel'), { path: '/logs/system', query: { settings: '1' } })
  assert.deepEqual(at('sec-updatecheck'), { path: '/about', query: {} })
  assert.deepEqual(at('sec-apitoken'), { path: '/settings', query: { tab: 'api', focus: 'sec-apitoken' } })
  assert.deepEqual(at('sec-timezone'), { path: '/settings', query: { tab: 'runtime', focus: 'sec-timezone' } })
})

test('页面同义词：搜功能说法能找到对应页面', () => {
  const entries = Object.keys(pageKeywords).map((path) => ({ id: 'page:' + path, kind: 'page', title: path, sub: '', path, keywords: pageKeywords[path] }))
  assert.ok(search(entries, '内网穿透').some((e) => e.path === '/frp'))
  assert.ok(search(entries, '自动续期').some((e) => e.path === '/ssl'))
  assert.ok(search(entries, '远程开机').some((e) => e.path === '/wol'))
  assert.ok(search(entries, '定时任务').some((e) => e.path === '/cron'))
})

test('模糊匹配：标题内按序缩写可命中，且排在直接包含之后', () => {
  assert.ok(isSubsequence('tsc', 'tailscale'))
  assert.ok(!isSubsequence('tsx', 'tailscale'))
  const a = page('Tailscale', '/mesh/tailscale')
  const b = page('Tailscale 备注', '/x', { sub: '' })
  assert.ok(score(a, 'tsc') > 0)
  assert.ok(score(a, 'tail') > score(a, 'tsc'))
  assert.equal(score(b, 'tzz'), 0)
  // 单字符不走模糊匹配
  assert.equal(score(a, 'z'), 0)
})

test('功能项排在页面之后、站点之前', () => {
  const entries = [
    { id: 'site:a', kind: 'site', title: 'nas.example.com', sub: '备份站', path: '/web' },
    { id: 'feature:x', kind: 'feature', title: '定时备份', sub: '', path: '/settings' },
    page('备份与迁移', '/settings'),
  ]
  assert.deepEqual(
    search(entries, '备份').map((e) => e.id),
    ['page:/settings', 'feature:x', 'site:a'],
  )
})

test('Layout 在空闲时提前挂载命令面板，最近访问记录与退出清除不依赖用户先打开面板', () => {
  const layout = readFileSync(fileURLToPath(new URL('../src/views/Layout.vue', import.meta.url)), 'utf8')
  const palette = readFileSync(fileURLToPath(new URL('../src/components/CommandPalette.vue', import.meta.url)), 'utf8')
  // 记录与清除写在面板组件的 afterEach 里
  assert.match(palette, /router\.afterEach\(/)
  assert.match(layout, /<CommandPalette v-if="used\.palette"/)
  assert.match(layout, /requestIdleCallback\(mount/)
  assert.match(layout, /const mount = \(\) => \{\s*used\.palette = true/)
})
