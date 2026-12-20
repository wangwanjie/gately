// 命令面板收藏、最近访问、搜索对象展示与隐私掩码测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { maskSensitive, isIPv6 } from '../src/privacy.ts'
import { highlightParts, matchedKeyword, displaySub, disambiguate } from '../src/paletteView.ts'
import {
  MAX_FAVORITES,
  MAX_RECENT,
  cleanQuery,
  clearRecent,
  favKey,
  loadFavorites,
  loadMask,
  loadRecent,
  pushRecent,
  recentKey,
  resolveFavorites,
  resolveRecent,
  saveFavorites,
  saveMask,
  saveRecent,
  toRecent,
  toggleFavorite,
} from '../src/paletteStore.ts'
import { ddnsEntries, search, siteEntries } from '../src/palette.ts'

function memStore() {
  const m = new Map()
  return {
    getItem: (k) => (m.has(k) ? m.get(k) : null),
    setItem: (k, v) => void m.set(k, String(v)),
    removeItem: (k) => void m.delete(k),
    m,
  }
}

// ---------- 隐私掩码 ----------

test('maskSensitive：IPv4 保留前两段与端口', () => {
  assert.equal(maskSensitive('192.168.1.10'), '192.168.*.*')
  assert.equal(maskSensitive('TCP 2222 → 192.168.1.10:22'), 'TCP 2222 → 192.168.*.*:22')
  assert.equal(maskSensitive('10.0.0.1, 172.16.5.4:8080'), '10.0.*.*, 172.16.*.*:8080')
})

test('maskSensitive：IPv6 只留第一组，带方括号与端口', () => {
  assert.equal(maskSensitive('fd00::1'), 'fd00:••••')
  assert.equal(maskSensitive('2001:db8:85a3:0:0:8a2e:370:7334'), '2001:••••')
  assert.equal(maskSensitive('[fd00::1]:8080'), '[fd00:••••]:8080')
  assert.equal(maskSensitive('::1'), ':••••')
})

test('maskSensitive：URL 主机名整体掩码，保留协议、端口与路径，去掉用户信息', () => {
  assert.equal(maskSensitive('https://nas.example.com'), 'https://••••')
  assert.equal(maskSensitive('http://192.168.1.5:8096/web/index.html'), 'http://••••:8096/web/index.html')
  assert.equal(maskSensitive('https://user:pw@host.local:8443/x'), 'https://••••:8443/x')
  assert.equal(maskSensitive('http://[fd00::1]:80/'), 'http://••••:80/')
})

test('maskSensitive：边界与不误伤', () => {
  assert.equal(maskSensitive(''), '')
  assert.equal(maskSensitive('监听 HTTPS :443'), '监听 HTTPS :443')
  assert.equal(maskSensitive('12:30:45'), '12:30:45')
  assert.equal(maskSensitive('version 1.2.3'), 'version 1.2.3')
  assert.equal(maskSensitive('999.1.1.1'), '999.1.1.1')
  assert.equal(maskSensitive('1.2.3.4.5'), '1.2.3.4.5')
  assert.equal(maskSensitive('nas.example.com'), 'nas.example.com')
})

test('maskSensitive：含中文', () => {
  assert.equal(maskSensitive('转发到 192.168.0.8:3389（远程桌面）'), '转发到 192.168.*.*:3389（远程桌面）')
  assert.equal(maskSensitive('访问 https://家.example.com'), '访问 https://••••')
  assert.equal(maskSensitive('主机 fe80::1%eth0 与 10.1.2.3'), '主机 fe80:••••%eth0 与 10.1.*.*')
})

test('isIPv6 校验', () => {
  assert.ok(isIPv6('::1'))
  assert.ok(isIPv6('fe80::1'))
  assert.ok(isIPv6('1:2:3:4:5:6:7:8'))
  assert.ok(!isIPv6('1:2:3'))
  assert.ok(!isIPv6('1::2::3'))
  assert.ok(!isIPv6('12345::1'))
})

// ---------- 收藏与最近访问 ----------

test('toggleFavorite：添加在前、再次点击取消、超过上限丢弃最旧', () => {
  let l = toggleFavorite([], 'a')
  l = toggleFavorite(l, 'b')
  assert.deepEqual(l, ['b', 'a'])
  assert.deepEqual(toggleFavorite(l, 'a'), ['b'])
  let big = []
  for (let i = 0; i < MAX_FAVORITES + 5; i++) {
    big = toggleFavorite(big, 'id' + i)
  }
  assert.equal(big.length, MAX_FAVORITES)
  assert.equal(big[0], 'id' + (MAX_FAVORITES + 4))
})

test('resolveFavorites：已删除的条目安静忽略', () => {
  const entries = [{ id: 'site:a', kind: 'site', title: 'a', sub: '', path: '/web' }]
  assert.deepEqual(resolveFavorites(['site:gone', 'site:a'], entries).map((e) => e.id), ['site:a'])
})

test('pushRecent：去重、最新在前、最多 8 条', () => {
  let l = []
  for (let i = 0; i < 12; i++) {
    l = pushRecent(l, { id: 'p' + i, kind: 'page', title: 'x', sub: '', path: '/' })
  }
  assert.equal(l.length, MAX_RECENT)
  l = pushRecent(l, { id: 'p5', kind: 'page', title: 'x', sub: '', path: '/' })
  assert.equal(l[0].id, 'p5')
  assert.equal(l.filter((x) => x.id === 'p5').length, 1)
})

test('toRecent / cleanQuery：丢弃像凭据的参数', () => {
  const r = toRecent({ id: 'x', kind: 'page', title: 't', sub: 's', path: '/settings', query: { tab: 'api', token: 'abc', apiSecret: 'z' } })
  assert.deepEqual(r.query, { tab: 'api' })
  assert.equal(cleanQuery({ token: 'a' }), undefined)
  assert.equal(cleanQuery(null), undefined)
})

test('resolveRecent：数据已读取时忽略已删除的站点，页面条目保留快照', () => {
  const rec = [
    { id: 'site:gone', kind: 'site', title: 'g', sub: '', path: '/web' },
    { id: 'page:/ddns', kind: 'page', title: 'DDNS', sub: '', path: '/ddns' },
    { id: 'site:a', kind: 'site', title: 'old', sub: '', path: '/web' },
  ]
  const entries = [{ id: 'site:a', kind: 'site', title: 'new', sub: '', path: '/web' }]
  assert.deepEqual(resolveRecent(rec, entries, true).map((e) => e.title), ['DDNS', 'new'])
  // 数据尚未读取完时保留快照
  assert.equal(resolveRecent(rec, entries, false).length, 3)
})

test('存储读写：按用户分开、损坏内容丢弃、清除最近访问', () => {
  const s = memStore()
  saveFavorites(s, 'alice', ['a'])
  saveFavorites(s, 'bob', ['b'])
  saveFavorites(s, '', ['shared'])
  assert.deepEqual(loadFavorites(s, 'alice'), ['a'])
  assert.deepEqual(loadFavorites(s, 'bob'), ['b'])
  assert.deepEqual(loadFavorites(s, ''), ['shared'])
  assert.ok(favKey('alice').startsWith('gately-palette-'))
  s.setItem(favKey('bad'), '{oops')
  assert.deepEqual(loadFavorites(s, 'bad'), [])
  s.setItem(favKey('bad2'), JSON.stringify([1, 'ok', null]))
  assert.deepEqual(loadFavorites(s, 'bad2'), ['ok'])

  saveRecent(s, 'alice', [{ id: 'p', kind: 'page', title: 'T', sub: '', path: '/a' }, { id: 'q', kind: 'bogus', title: 'T', path: '/a' }])
  // 类别非法的记录被丢弃
  assert.equal(loadRecent(s, 'alice').length, 1)
  assert.equal(loadRecent(s, 'bob').length, 0)
  clearRecent(s, 'alice')
  assert.equal(s.getItem(recentKey('alice')), null)
})

test('隐私开关默认关闭并可持久化', () => {
  const s = memStore()
  assert.equal(loadMask(s), false)
  saveMask(s, true)
  assert.equal(loadMask(s), true)
  saveMask(s, false)
  assert.equal(loadMask(s), false)
})

// ---------- 搜索对象展示 ----------

test('highlightParts：命中片段标记、不区分大小写、合并重叠、特殊字符原样保留', () => {
  assert.deepEqual(highlightParts('Nas.Example.com', 'nas'), [
    { text: 'Nas', hit: true },
    { text: '.Example.com', hit: false },
  ])
  assert.deepEqual(highlightParts('abcde', 'ab bc'), [
    { text: 'abc', hit: true },
    { text: 'de', hit: false },
  ])
  assert.deepEqual(highlightParts('<b>x</b>', 'x'), [
    { text: '<b>', hit: false },
    { text: 'x', hit: true },
    { text: '</b>', hit: false },
  ])
  assert.deepEqual(highlightParts('文件服务', '服务'), [
    { text: '文件', hit: false },
    { text: '服务', hit: true },
  ])
  assert.deepEqual(highlightParts('abc', ''), [{ text: 'abc', hit: false }])
  assert.deepEqual(highlightParts('', 'a'), [{ text: '', hit: false }])
  assert.deepEqual(highlightParts('abc', 'zzz'), [{ text: 'abc', hit: false }])
})

test('matchedKeyword：只靠隐藏关键词命中时给出原因', () => {
  const e = { id: 'p', kind: 'page', title: 'FRP', sub: '内网穿透', path: '/frp', keywords: 'frp tunnel penetrate' }
  assert.equal(matchedKeyword(e, 'tunnel', e.sub), 'tunnel')
  assert.equal(matchedKeyword(e, 'frp', e.sub), '')
  assert.equal(matchedKeyword(e, '', e.sub), '')
})

test('同名站点靠所属监听区分，同任务同名记录编号区分', () => {
  const sites = siteEntries([
    { key: 'l1', name: 'HTTP', port: 80, sites: [{ key: 's1', domains: ['a.example.com'] }] },
    { key: 'l2', name: 'HTTPS', port: 443, sites: [{ key: 's2', domains: ['a.example.com'] }] },
  ])
  const label = (k) => (k === 'listener' ? '监听' : '任务')
  const subs = sites.map((e) => displaySub(e, label, false))
  assert.deepEqual(subs, ['监听 HTTP :80', '监听 HTTPS :443'])
  assert.notEqual(subs[0], subs[1])

  const recs = ddnsEntries([{ key: 't1', name: '阿里云', records: [{ key: 'r1', zone: 'x.com', sub: 'www', type: 'A' }, { key: 'r2', zone: 'x.com', sub: 'www', type: 'A' }] }])
  const rows = recs.map((e) => ({ id: e.id, kind: e.kind, title: e.title, sub: displaySub(e, label, false) }))
  assert.equal(rows[0].sub, '任务 阿里云 · A')
  assert.deepEqual([...disambiguate(rows)], [['ddns:t1/r2', 2]])
})

test('displaySub 开启隐私后掩码副文字，且收藏同分靠前', () => {
  const e = { id: 'f', kind: 'forward', title: 'ssh', sub: 'TCP 22 → 192.168.1.2:22', path: '/portforward' }
  assert.equal(displaySub(e, () => '', true), 'TCP 22 → 192.168.*.*:22')
  const a = { id: 'a', kind: 'cert', title: 'x1.com', sub: '', path: '/ssl' }
  const b = { id: 'b', kind: 'cert', title: 'x2.com', sub: '', path: '/ssl' }
  assert.deepEqual(search([a, b], 'x', 8, new Set(['b'])).map((x) => x.id), ['b', 'a'])
  assert.deepEqual(search([a, b], 'x').map((x) => x.id), ['a', 'b'])
})
