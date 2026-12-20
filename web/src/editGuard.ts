// 编辑弹窗未保存保护用到的纯函数：生成可比较的快照并判断是否有修改。
// 与 Vue、Element Plus 无关，便于单测；组合函数见 composables/useEditGuard.ts。

// StringMap 为比较前对字符串值的替换
type StringMap = (s: string) => string

// normalize 把编辑值整理成可稳定比较的结构：
// - 对象按键名排序，值为 undefined 或 null 的键视为不存在（接口返回 null、清空选择框得到 undefined，都表示没有值）；
// - 数组保持顺序（顺序本身是配置的一部分，如后端列表、匹配规则）；
// - Date 转为时间戳，Set/Map 转为数组；函数与 Symbol 忽略；
// - 循环引用记为固定标记，避免死循环；
// - mapString 可替换字符串值后再比较（如把已揭示的密钥明文换回脱敏占位符）。
function normalize(value: unknown, seen: WeakSet<object>, mapString?: StringMap): unknown {
  if (value === null || value === undefined) {
    return null
  }
  const type = typeof value
  if (type === 'string') {
    return mapString ? mapString(value as string) : value
  }
  if (type === 'function' || type === 'symbol') {
    return null
  }
  if (type === 'number') {
    // NaN 与 Infinity 在 JSON 里都会变成 null，这里保留区分
    return Number.isFinite(value as number) ? value : String(value)
  }
  if (type !== 'object') {
    return value
  }
  const obj = value as object
  if (seen.has(obj)) {
    return '[circular]'
  }
  seen.add(obj)
  try {
    if (obj instanceof Date) {
      return { $date: obj.getTime() }
    }
    if (Array.isArray(obj)) {
      return obj.map((v) => normalize(v, seen, mapString))
    }
    if (obj instanceof Set) {
      return { $set: [...obj].map((v) => normalize(v, seen, mapString)) }
    }
    if (obj instanceof Map) {
      return { $map: [...obj.entries()].map(([k, v]) => [normalize(k, seen, mapString), normalize(v, seen, mapString)]) }
    }
    const out: Record<string, unknown> = {}
    for (const key of Object.keys(obj).sort()) {
      const v = (obj as Record<string, unknown>)[key]
      if (v === undefined || v === null || typeof v === 'function' || typeof v === 'symbol') {
        continue
      }
      out[key] = normalize(v, seen, mapString)
    }
    return out
  } finally {
    // 同一对象在不同分支各出现一次不算循环，退出当前分支后移除
    seen.delete(obj)
  }
}

// snapshot 返回编辑值的快照字符串，键顺序不同、多出 undefined 字段时结果相同。
export function snapshot(value: unknown, mapString?: StringMap): string {
  return JSON.stringify(normalize(value, new WeakSet(), mapString))
}

// maskRevealed 返回字符串替换函数：等于已揭示明文的字符串按脱敏占位符比较。
// 点击「显示」取回明文只是查看，提交明文与提交占位符等价（后端都保留原值），不算修改。
export function maskRevealed(revealed: ReadonlySet<string>, mask: string): StringMap | undefined {
  if (revealed.size === 0) {
    return undefined
  }
  return (s: string) => (s !== '' && revealed.has(s) ? mask : s)
}

// sameValue 深比较两个编辑值是否等价（规则同 snapshot）。
export function sameValue(a: unknown, b: unknown): boolean {
  return snapshot(a) === snapshot(b)
}

// isDirty 判断当前值相对打开时的快照是否有修改；没有快照（未打开或已保存）时视为没有修改。
export function isDirty(base: string | null, current: unknown, mapString?: StringMap): boolean {
  if (base === null) {
    return false
  }
  return snapshot(current, mapString) !== base
}
