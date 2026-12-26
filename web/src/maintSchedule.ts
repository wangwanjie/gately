// 维护时段：可用性监控的维护窗口与 Web 服务的维护计划共用的字段与校验（后端见 internal/maintwin）

export type ScheduleKind = 'once' | 'daily' | 'weekly'

// Schedule：once 的 start、end 为 RFC 3339 时间；daily、weekly 的 start 为实例时区的 HH:MM，duration 为分钟，days 为 weekly 生效的星期（0 为周日）
export interface Schedule {
  kind: ScheduleKind
  start: string
  end: string
  duration: number
  days: number[]
}

export type ScheduleError = '' | 'start' | 'range' | 'duration' | 'days'

// clockValid 校验 HH:MM
export function clockValid(s: string): boolean {
  return /^([01]\d|2[0-3]):[0-5]\d$/.test(s)
}

// scheduleError 校验时段，返回错误类别，通过时为空串
export function scheduleError(s: Schedule): ScheduleError {
  if (s.kind === 'once') {
    const a = new Date(s.start).getTime()
    const b = new Date(s.end).getTime()
    if (Number.isNaN(a) || Number.isNaN(b)) {
      return 'start'
    }
    return b > a ? '' : 'range'
  }
  if (!clockValid(s.start)) {
    return 'start'
  }
  if (!(s.duration >= 1 && s.duration <= 10080)) {
    return 'duration'
  }
  if (s.kind === 'weekly' && s.days.length === 0) {
    return 'days'
  }
  return ''
}

// cleanSchedule 清空当前重复方式用不到的字段，用于提交
export function cleanSchedule<T extends Schedule>(s: T): T {
  const out = { ...s }
  if (s.kind !== 'once') {
    out.end = ''
  }
  if (s.kind !== 'weekly') {
    out.days = []
  }
  return out
}

// isoOffset 取出 ISO 时间末尾的时区偏移（如 +08:00、Z），用于按实例时区显示接口返回的时间
export function isoOffset(iso: string | null | undefined): string {
  return (iso ?? '').match(/(Z|[+-]\d{2}:\d{2})$/)?.[1] ?? ''
}
