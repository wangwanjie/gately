// 维护时段的文案与表单校验规则，供可用性监控的维护窗口与 Web 服务的维护计划共用
import { useI18n } from 'vue-i18n'
import { scheduleError, type Schedule, type ScheduleError } from '../maintSchedule'

export function useSchedule() {
  const { t } = useI18n()

  function kindLabel(k: string): string {
    return k === 'once' ? t('uptime.kindOnce') : k === 'daily' ? t('uptime.kindDaily') : t('uptime.kindWeekly')
  }

  function dayName(d: number): string {
    switch (d) {
      case 1:
        return t('uptime.day1')
      case 2:
        return t('uptime.day2')
      case 3:
        return t('uptime.day3')
      case 4:
        return t('uptime.day4')
      case 5:
        return t('uptime.day5')
      case 6:
        return t('uptime.day6')
      default:
        return t('uptime.day0')
    }
  }

  // scheduleText 描述时段，fmt 把一次性时段的 ISO 时间格式化成要显示的文字
  function scheduleText(s: Schedule, fmt: (iso: string) => string): string {
    if (s.kind === 'once') {
      return t('uptime.windowRange', { from: fmt(s.start), to: fmt(s.end) })
    }
    if (s.kind === 'weekly') {
      const order = [1, 2, 3, 4, 5, 6, 0]
      const days = order.filter((d) => (s.days ?? []).includes(d)).map(dayName).join(t('uptime.separator'))
      return t('uptime.windowWeekly', { days, start: s.start, minutes: s.duration })
    }
    return t('uptime.windowDaily', { start: s.start, minutes: s.duration })
  }

  function errorText(s: Schedule, code: ScheduleError): string {
    switch (code) {
      case 'start':
        return s.kind === 'once' ? t('uptime.errOnceStart') : t('uptime.errTimeSlot')
      case 'range':
        return t('uptime.errOnceRange')
      case 'duration':
        return t('uptime.errDuration')
      default:
        return t('uptime.errDays')
    }
  }

  // scheduleRules 返回 start、duration、days 三个字段的校验规则，各字段只显示自己的错误
  function scheduleRules(form: () => Schedule) {
    const rule = (...codes: ScheduleError[]) => [
      {
        validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => {
          const code = scheduleError(form())
          cb(code && codes.includes(code) ? new Error(errorText(form(), code)) : undefined)
        },
        trigger: 'change',
      },
    ]
    return { start: rule('start', 'range'), duration: rule('duration'), days: rule('days') }
  }

  return { kindLabel, dayName, scheduleText, scheduleRules }
}
