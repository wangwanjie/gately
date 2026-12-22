// 容器状态到动作的统一矩阵：卡片行内按钮、「更多」菜单、详情页标签、状态筛选都从这里取，避免各处各判一套。
// 判断顺序：先看权限（只读）、引擎是否可用、容器是否正忙（升级/重建中）或本行有提交中的请求、是否 Gately 自身，再看运行状态。
// 纯函数，不依赖界面与网络。

export type ActionKey = 'logs' | 'term' | 'detail' | 'start' | 'unpause' | 'restart' | 'stop' | 'pause' | 'kill' | 'files' | 'edit' | 'rename' | 'commit' | 'check' | 'upgrade' | 'delete'

// StateGroup：运行中（含健康检查失败）、已暂停、已停止（created/exited）、瞬态或未知（restarting/dead/removing/其他）
export type StateGroup = 'running' | 'paused' | 'stopped' | 'transient'

// 不可用原因：自身保护、自身只能走专用升级、正忙、引擎失联、本行请求提交中
export type ActionHint = 'self' | 'selfRebuild' | 'busy' | 'offline' | 'pending'

export interface ActionItem {
  key: ActionKey
  disabled?: boolean
  hint?: ActionHint
  // 菜单里在此项之前加分隔线
  divided?: boolean
}

export interface ActionSet {
  inline: ActionItem[]
  menu: ActionItem[]
}

export interface ActionTarget {
  state: string
  status?: string
  self?: boolean
  busy?: boolean
  update?: { hasUpdate?: boolean }
}

export interface ActionCtx {
  // 只读账号：只保留查看类（日志、详情）
  readonly: boolean
  // 引擎可用；失联时保留查看，写动作置灰
  online: boolean
  // 本行有提交中的请求
  pending?: boolean
}

// READ_ACTIONS 为只读账号也能使用的动作；终端（exec）与容器文件按后端权限属于写权限
const READ_ACTIONS = new Set<ActionKey>(['logs', 'detail'])

export function isWriteAction(key: ActionKey): boolean {
  return !READ_ACTIONS.has(key)
}

export function stateGroup(state: string): StateGroup {
  switch (state) {
    case 'running':
      return 'running'
    case 'paused':
      return 'paused'
    case 'created':
    case 'exited':
      return 'stopped'
    default:
      return 'transient'
  }
}

// exitCodeOf 从状态文本「Exited (1) 1 hour ago」取退出码，取不到时返回 undefined
export function exitCodeOf(status?: string): number | undefined {
  const m = /^Exited \((-?\d+)\)/.exec(status ?? '')
  return m ? Number(m[1]) : undefined
}

// item 生成一个动作项，并按上下文统一套上禁用原因：引擎失联、正忙、提交中的写动作不可用
function item(key: ActionKey, c: ActionTarget, ctx: ActionCtx, extra: Partial<ActionItem> = {}): ActionItem {
  const it: ActionItem = { key, ...extra }
  if (!isWriteAction(key) || it.disabled) {
    return it
  }
  if (!ctx.online) {
    return { ...it, disabled: true, hint: 'offline' }
  }
  if (c.busy) {
    return { ...it, disabled: true, hint: 'busy' }
  }
  if (ctx.pending) {
    return { ...it, disabled: true, hint: 'pending' }
  }
  return it
}

// containerActions 返回一个容器在当前上下文下的行内动作与「更多」菜单
export function containerActions(c: ActionTarget, ctx: ActionCtx): ActionSet {
  const g = stateGroup(c.state)
  const self = !!c.self
  if (ctx.readonly) {
    // 只读：日志始终可看；瞬态容器另给详情入口
    return { inline: g === 'transient' ? [item('logs', c, ctx), item('detail', c, ctx)] : [item('logs', c, ctx)], menu: [] }
  }
  // 自身容器：停止会断开管理链路，编辑重建只能走专用升级路径
  const selfOff = (key: ActionKey, hint: ActionHint, extra: Partial<ActionItem> = {}) => item(key, c, ctx, self ? { ...extra, disabled: true, hint } : extra)
  // 镜像相关与配置类动作，各状态通用
  const common = (): ActionItem[] => {
    const list = [selfOff('edit', 'selfRebuild', { divided: true }), item('rename', c, ctx), item('commit', c, ctx), item('check', c, ctx, { divided: true })]
    if (c.update?.hasUpdate) {
      list.push(item('upgrade', c, ctx))
    }
    if (!self) {
      list.push(item('delete', c, ctx, { divided: true }))
    }
    return list
  }
  switch (g) {
    case 'running': {
      const menu = [item('restart', c, ctx), selfOff('stop', 'self')]
      if (!self) {
        menu.push(item('pause', c, ctx), item('kill', c, ctx))
      }
      menu.push(item('files', c, ctx, { divided: true }), ...common())
      return { inline: [item('logs', c, ctx), item('term', c, ctx)], menu }
    }
    case 'paused': {
      // 已暂停：恢复调用 unpause；终端需要恢复运行后才能用，不放入口
      const menu: ActionItem[] = []
      if (!self) {
        menu.push(item('kill', c, ctx))
      }
      menu.push(item('files', c, ctx, { divided: menu.length > 0 }), ...common())
      return { inline: [item('logs', c, ctx), item('unpause', c, ctx)], menu }
    }
    case 'stopped':
      return { inline: [item('start', c, ctx), item('logs', c, ctx)], menu: [item('files', c, ctx), ...common()] }
    default: {
      // 重启中可以停止或强制终止以打断循环；dead 只能删除；removing 等瞬态不开放写动作
      const menu: ActionItem[] = []
      if (c.state === 'restarting') {
        menu.push(selfOff('stop', 'self'))
        if (!self) {
          menu.push(item('kill', c, ctx))
        }
      } else if (c.state === 'dead' && !self) {
        menu.push(item('delete', c, ctx))
      }
      return { inline: [item('logs', c, ctx), item('detail', c, ctx)], menu }
    }
  }
}

// StateFilter：全部、运行中、已停止（仅 exited）、异常、可升级，以及更多筛选里的已暂停、已创建、重启中
export type StateFilter = 'all' | 'running' | 'stopped' | 'problem' | 'upgrade' | 'paused' | 'created' | 'restarting'

// matchesState 判断容器是否落在状态筛选内（可升级由调用方另判，这里放行）；异常与运行状态允许交叉
export function matchesState(c: { state: string; status?: string }, filter: string, isProblem: (c: { state: string; status?: string }) => boolean): boolean {
  switch (filter) {
    case 'running':
      return c.state === 'running'
    case 'stopped':
      return c.state === 'exited'
    case 'problem':
      return isProblem(c)
    case 'paused':
    case 'created':
    case 'restarting':
      return c.state === filter
    default:
      return true
  }
}

// detailTabs 返回详情抽屉各标签的可用性：终端与监控需要运行中，终端与文件需要写权限
export function detailTabs(c: { state: string } | undefined, readonly: boolean): { term: boolean; stats: boolean; files: boolean; showTerm: boolean; showFiles: boolean } {
  const running = c?.state === 'running'
  return { term: running && !readonly, stats: running, files: !readonly, showTerm: !readonly, showFiles: !readonly }
}

// OverviewIssue 为概览顶部的异常摘要项，kind 对应文案键 dockerUx.issue.<kind>
export interface OverviewIssue {
  kind: 'unhealthy' | 'restarts' | 'exitCode' | 'killed' | 'restarting'
  params: Record<string, string | number>
}

// overviewIssues 从已有的 healthStatus、restartCount、exitCode 提取需要先看的异常；退出码 137 单独说明
export function overviewIssues(d: { state: string; healthStatus?: string; restartCount?: number; exitCode?: number }): OverviewIssue[] {
  const out: OverviewIssue[] = []
  if (d.state === 'restarting') {
    out.push({ kind: 'restarting', params: {} })
  }
  if (d.healthStatus === 'unhealthy') {
    out.push({ kind: 'unhealthy', params: {} })
  }
  if ((d.restartCount ?? 0) > 0) {
    out.push({ kind: 'restarts', params: { count: d.restartCount ?? 0 } })
  }
  if (d.state !== 'running' && d.state !== 'paused' && d.exitCode) {
    out.push({ kind: d.exitCode === 137 ? 'killed' : 'exitCode', params: { code: d.exitCode } })
  }
  return out
}
