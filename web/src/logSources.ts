// 日志来源的纯逻辑：过滤与初始来源解析，供日志页与手机端来源选择器使用。
export interface LogSourceOption {
  label: string
  value: string
}

// filterLogSources 按关键词过滤来源，匹配显示名称或模块标识（忽略大小写与首尾空白）。
// 关键词为空时返回全部来源。
export function filterLogSources(options: LogSourceOption[], keyword: string): LogSourceOption[] {
  const kw = keyword.trim().toLowerCase()
  if (!kw) {
    return options
  }
  return options.filter((o) => o.label.toLowerCase().includes(kw) || o.value.toLowerCase().includes(kw))
}

// resolveLogSource 返回地址栏参数对应的来源；参数缺失或不在可选来源里时回到 system。
export function resolveLogSource(initial: unknown, options: LogSourceOption[]): string {
  const v = String(initial ?? 'system')
  return options.some((o) => o.value === v) ? v : 'system'
}

// LogSourceGroup 为按导航分组的来源，供桌面与手机的可搜索选择器分组显示
export interface LogSourceGroup {
  label: string
  options: LogSourceOption[]
}

// groupLogSources 按 group 字段分组，保持首次出现的顺序；关键词过滤后空分组不显示
export function groupLogSources(options: (LogSourceOption & { group?: string })[], keyword = ''): LogSourceGroup[] {
  const out: LogSourceGroup[] = []
  for (const o of filterLogSources(options, keyword)) {
    const label = (o as { group?: string }).group ?? ''
    let g = out.find((x) => x.label === label)
    if (!g) {
      g = { label, options: [] }
      out.push(g)
    }
    g.options.push(o)
  }
  return out
}

// 最近查看的模块：只保存模块 ID（不含任何日志内容或搜索词），按实例来源（浏览器存储本身按站点隔离）
export const RECENT_KEY = 'gately.logs.recent'
export const RECENT_MAX = 5

type Store = Pick<Storage, 'getItem' | 'setItem'>

// loadRecent 读取最近查看的模块，过滤掉当前不可用的（被裁剪、停用或无权限）
export function loadRecent(store: Store | undefined, valid: string[]): string[] {
  try {
    const v = JSON.parse(store?.getItem(RECENT_KEY) ?? '[]')
    if (!Array.isArray(v)) {
      return []
    }
    return v.filter((x): x is string => typeof x === 'string' && valid.includes(x)).slice(0, RECENT_MAX)
  } catch {
    return []
  }
}

// pushRecent 把模块放到最近列表最前面并保存；system 不计入（始终单独显示）
export function pushRecent(store: Store | undefined, list: string[], id: string): string[] {
  if (!id || id === 'system') {
    return list
  }
  const next = [id, ...list.filter((x) => x !== id)].slice(0, RECENT_MAX)
  try {
    store?.setItem(RECENT_KEY, JSON.stringify(next))
  } catch {
    // 存储不可用时只在本页生效
  }
  return next
}
