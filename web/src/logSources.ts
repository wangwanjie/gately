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
