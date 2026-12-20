// 命令面板的收藏、最近访问与隐私开关：纯函数与 localStorage 读写，不依赖 Vue，便于单元测试。
// 键名带 gately-palette- 前缀；收藏与最近访问按用户名分开保存，取不到用户名时用共享键。
import type { PaletteEntry } from './palette.ts'

export const MAX_FAVORITES = 30
export const MAX_RECENT = 8

// 存储接口：与 localStorage 的子集一致，测试里用 Map 实现
export interface KV {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
}

export const MASK_KEY = 'gately-palette-mask'

function userPart(user: string): string {
  return user ? encodeURIComponent(user) : '_shared'
}

export function favKey(user: string): string {
  return `gately-palette-fav:${userPart(user)}`
}

export function recentKey(user: string): string {
  return `gately-palette-recent:${userPart(user)}`
}

// RecentItem 最近访问记录：只存标识、标题、副文字、路径与查询参数
export interface RecentItem {
  id: string
  kind: PaletteEntry['kind']
  title: string
  sub: string
  path: string
  query?: Record<string, string>
}

const kinds = ['page', 'feature', 'site', 'forward', 'ddns', 'cert']
// 查询参数名像凭据时丢弃，保证不把令牌类参数写进浏览器存储
const sensitiveParam = /token|secret|passw|credential|auth|session|cookie/i

// cleanQuery 只保留字符串值且参数名不像凭据的查询参数
export function cleanQuery(q: unknown): Record<string, string> | undefined {
  if (!q || typeof q !== 'object') {
    return undefined
  }
  const out: Record<string, string> = {}
  for (const [k, v] of Object.entries(q as Record<string, unknown>)) {
    if (typeof v === 'string' && !sensitiveParam.test(k)) {
      out[k] = v
    }
  }
  return Object.keys(out).length ? out : undefined
}

// toRecent 从条目生成最近访问记录
export function toRecent(e: Pick<PaletteEntry, 'id' | 'kind' | 'title' | 'sub' | 'path' | 'query'>): RecentItem {
  const item: RecentItem = { id: e.id, kind: e.kind, title: e.title, sub: e.sub ?? '', path: e.path }
  const q = cleanQuery(e.query)
  if (q) {
    item.query = q
  }
  return item
}

// pushRecent 把记录放到最前，按 id 去重并截断到 max 条
export function pushRecent(list: RecentItem[], item: RecentItem, max = MAX_RECENT): RecentItem[] {
  return [item, ...list.filter((x) => x.id !== item.id)].slice(0, max)
}

// toggleFavorite 切换收藏：已收藏则移除，否则放到最前；超过上限时丢弃最旧的
export function toggleFavorite(ids: string[], id: string, max = MAX_FAVORITES): string[] {
  if (ids.includes(id)) {
    return ids.filter((x) => x !== id)
  }
  return [id, ...ids].slice(0, max)
}

// resolveFavorites 按收藏顺序取出仍存在的条目；已删除的站点等安静忽略
export function resolveFavorites(ids: string[], entries: PaletteEntry[]): PaletteEntry[] {
  const byId = new Map(entries.map((e) => [e.id, e]))
  const out: PaletteEntry[] = []
  for (const id of ids) {
    const e = byId.get(id)
    if (e) {
      out.push(e)
    }
  }
  return out
}

// resolveRecent 把最近访问转成条目：条目仍存在时用最新内容，否则用记录里的快照；
// 配置数据已读取完（dataReady）时，找不到的数据条目（已删除的站点等）直接忽略，页面类条目保留
export function resolveRecent(list: RecentItem[], entries: PaletteEntry[], dataReady: boolean): PaletteEntry[] {
  const byId = new Map(entries.map((e) => [e.id, e]))
  const out: PaletteEntry[] = []
  for (const r of list) {
    const fresh = byId.get(r.id)
    if (fresh) {
      out.push(fresh)
    } else if (r.kind === 'page' || r.kind === 'feature' || !dataReady) {
      out.push({ id: r.id, kind: r.kind, title: r.title, sub: r.sub, path: r.path, query: r.query })
    }
  }
  return out
}

function readJSON(store: KV, key: string): unknown {
  try {
    const raw = store.getItem(key)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

function writeJSON(store: KV, key: string, v: unknown) {
  try {
    store.setItem(key, JSON.stringify(v))
  } catch {
    // 存储不可用（隐私模式、配额）时只在本次会话生效
  }
}

// loadFavorites 读取收藏列表，格式不对的内容丢弃
export function loadFavorites(store: KV, user: string): string[] {
  const v = readJSON(store, favKey(user))
  if (!Array.isArray(v)) {
    return []
  }
  return v.filter((x): x is string => typeof x === 'string' && x.length > 0).slice(0, MAX_FAVORITES)
}

export function saveFavorites(store: KV, user: string, ids: string[]) {
  writeJSON(store, favKey(user), ids.slice(0, MAX_FAVORITES))
}

// loadRecent 读取最近访问，逐条校验字段，格式不对的丢弃
export function loadRecent(store: KV, user: string): RecentItem[] {
  const v = readJSON(store, recentKey(user))
  if (!Array.isArray(v)) {
    return []
  }
  const out: RecentItem[] = []
  for (const x of v) {
    if (x && typeof x.id === 'string' && typeof x.title === 'string' && typeof x.path === 'string' && kinds.includes(x.kind)) {
      out.push({ id: x.id, kind: x.kind, title: x.title, sub: typeof x.sub === 'string' ? x.sub : '', path: x.path, query: cleanQuery(x.query) })
    }
  }
  return out.slice(0, MAX_RECENT)
}

export function saveRecent(store: KV, user: string, list: RecentItem[]) {
  writeJSON(store, recentKey(user), list.slice(0, MAX_RECENT))
}

export function clearRecent(store: KV, user: string) {
  try {
    store.removeItem(recentKey(user))
  } catch {
    // 忽略
  }
}

export function loadMask(store: KV): boolean {
  try {
    return store.getItem(MASK_KEY) === '1'
  } catch {
    return false
  }
}

export function saveMask(store: KV, on: boolean) {
  try {
    store.setItem(MASK_KEY, on ? '1' : '0')
  } catch {
    // 忽略
  }
}
