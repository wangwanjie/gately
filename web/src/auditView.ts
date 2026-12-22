// 操作审计的显示转换：把「方法 + 路径」表达为「操作者 + 动作 + 对象 + 结果」，HTTP 方法与路径留在技术详情里。纯函数，便于单元测试。

export interface AuditEntryLike {
  actor: string
  category: string
  module?: string
  method?: string
  path?: string
  status?: number
  detail?: string
}

// 动作：按方法与路径末段判断；路径末段是常见动作词时视为执行该动作
export type AuditVerb = 'login' | 'loginFailed' | 'create' | 'update' | 'delete' | 'run' | 'enable' | 'view' | 'other'

const RUN_WORDS = new Set(['run', 'renew', 'deploy', 'restart', 'start', 'stop', 'test', 'reconnect', 'wake', 'shutdown', 'copy', 'rotate', 'import', 'upgrade', 'update', 'install', 'uninstall', 'reset', 'apply', 'confirm', 'rollback', 'restore', 'sync', 'ban', 'unban', 'kill', 'remote-delete'])

// auditVerb 返回审计记录的动作类别
export function auditVerb(e: AuditEntryLike): AuditVerb {
  if (e.category === 'login') {
    return (e.status ?? 0) >= 400 ? 'loginFailed' : 'login'
  }
  const segs = (e.path ?? '').split('?')[0].split('/').filter(Boolean)
  const last = segs[segs.length - 1] ?? ''
  if (e.category === 'access' || e.method === 'GET') {
    return 'view'
  }
  if (last === 'enable' || last === 'disable') {
    return 'enable'
  }
  if (e.method === 'POST' && RUN_WORDS.has(last)) {
    return 'run'
  }
  switch (e.method) {
    case 'POST':
      return 'create'
    case 'PUT':
    case 'PATCH':
      return 'update'
    case 'DELETE':
      return 'delete'
  }
  return 'other'
}

// auditObject 返回操作的对象：去掉 /api/<模块> 前缀后的路径（集合/ID），动作词作为动作不重复显示
export function auditObject(e: AuditEntryLike): string {
  const segs = (e.path ?? '').split('?')[0].split('/').filter(Boolean)
  let rest = segs[0] === 'api' ? segs.slice(1) : segs
  if (e.module && rest[0] === e.module) {
    rest = rest.slice(1)
  }
  const verb = auditVerb(e)
  if ((verb === 'run' || verb === 'enable') && rest.length > 1) {
    rest = rest.slice(0, -1)
  }
  return rest.map((s) => decodeURIComponentSafe(s)).join('/')
}

function decodeURIComponentSafe(s: string): string {
  try {
    return decodeURIComponent(s)
  } catch {
    return s
  }
}

// auditAction 返回动作词（run 类保留原始动作，便于看出执行了什么）
export function auditAction(e: AuditEntryLike): string {
  const segs = (e.path ?? '').split('?')[0].split('/').filter(Boolean)
  return segs[segs.length - 1] ?? ''
}

// auditOk 判断结果是否成功：没有状态码（非请求类记录）视为成功
export function auditOk(e: AuditEntryLike): boolean {
  return (e.status ?? 0) < 400
}
