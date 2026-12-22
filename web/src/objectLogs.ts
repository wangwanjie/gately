// 对象日志入口：各模块的对象卡片「更多 → 日志」或历史详情的「相关日志」打开同一个全局对话框，
// 复用 LogViewer，按对象的日志来源（或 Web 服务的站点、监听器）带入入口约束。
import { reactive, type Component } from 'vue'
import { ScrollText } from 'lucide-vue-next'
import { t } from './i18n'
import type { LogFilters } from './logFilters.ts'

export interface ObjectLogTarget {
  // 模块 ID：日志接口为 /api/<module>/logs
  module: string
  // 对话框标题里的对象名称（可能经过打码）
  title: string
  // 入口约束：日志来源（对象名称）、站点、监听器等，「重置筛选」保留
  scope: Partial<Pick<LogFilters, 'source' | 'site' | 'listener' | 'listenerLabel' | 'host' | 'ip' | 'objKey' | 'objName' | 'objText' | 'rid' | 'rule' | 'status'>>
  // 额外的初始筛选（例如 Web 只看 5xx、证书只看本次签发之后）
  filters?: Partial<LogFilters>
  // 按名称关联：历史日志只能按来源名称匹配，同名、改名、删除时有局限，对话框里提示
  nameMatched?: boolean
  // 模块专属的说明（例如数据来源的局限）
  note?: string
  // 跨模块查看（按关联 ID 串起同一请求或同一次执行在各模块的记录）；module 为空
  multi?: boolean
}

// relatedTarget 按关联 ID 跨模块查看：同一个 Web 请求的访问日志、WAF 与入侵防护记录，或同一次任务执行与它触发的通知
export function relatedTarget(rid: string): ObjectLogTarget {
  return { module: '', multi: true, title: t('logx.object.relatedTitle', { rid }), scope: { rid } }
}

export const objectLogs = reactive({
  visible: false,
  // 每次打开递增，让对话框重新挂载查看器
  seq: 0,
  target: null as ObjectLogTarget | null,
})

// openObjectLogs 打开对象日志对话框
export function openObjectLogs(t: ObjectLogTarget): void {
  objectLogs.target = t
  objectLogs.seq++
  objectLogs.visible = true
}

// objectLogUrl 返回对象日志的接口地址
export function objectLogUrl(module: string): string {
  return module ? `/api/${module}/logs` : '/api/logs'
}

// sourceScope 按名称关联的常见入口：日志来源即对象名称（规则名、任务名、实例名）
export function sourceScope(module: string, name: string, title = name, extra: Partial<ObjectLogTarget> = {}): ObjectLogTarget {
  return { module, title, scope: { source: name }, nameMatched: true, ...extra }
}

// ObjectRef 描述一个对象：key 为稳定 ID（配置里的 key），name 为名称（旧日志按名称关联）
export interface ObjectRef {
  key?: string
  name: string
}

// objectTarget 生成按对象查看日志的目标：带 obj 字段的日志按 key 精确匹配，旧日志按名称关联
// （来源等于名称或以「:名称」结尾；text 为 true 时消息里出现名称也算，用于来源不区分对象的模块）
export function objectTarget(module: string, obj: ObjectRef, extra: Partial<ObjectLogTarget> & { text?: boolean } = {}): ObjectLogTarget {
  const { text, ...rest } = extra
  return {
    module,
    title: obj.name || obj.key || module,
    scope: { objKey: obj.key ?? '', objName: obj.name, objText: text ? '1' : '' },
    nameMatched: true,
    ...rest,
  }
}

// logAction 返回对象卡片「更多」或行内操作里的「日志」项（RowActions / MoreActions 通用）
export function logAction(target: () => ObjectLogTarget): { key: string; label: string; icon: Component; run: () => void } {
  return { key: 'logs', label: t('logx.object.menu'), icon: ScrollText, run: () => openObjectLogs(target()) }
}
