// 删除或停用对象前的影响确认（管理体验第 5 阶段 5A）：先向后端查询谁在引用这个对象，在确认对话框中列出，
// 用户确认后再核对一次，配置在此期间变化时更新列表并要求重新确认。对话框由 ImpactDialog 显示（挂在 Layout）。
import { reactive } from 'vue'
import { api } from '../api'
import { moduleEnabled } from '../nav'
import { certUrl, fromCert, fromRefs, hasImpact, refsUrl, type ImpactAction, type ImpactInfo, type ImpactKind } from '../impact'

export interface ImpactOpts {
  kind: ImpactKind
  key: string
  name: string
  action: ImpactAction
  // 没有任何引用时对话框显示的说明，默认使用通用文案；传入原有的确认文案可保持提示一致
  message?: string
  // always 为停用时即使没有引用也弹出确认（如停用仍有启用站点的监听），对话框显示 message
  always?: boolean
}

export const impactState = reactive({
  visible: false,
  loading: false,
  busy: false,
  // 影响无法核对（请求失败）：对话框退回普通确认
  failed: false,
  // 确认过程中配置发生了变化，列表已更新，需要再次确认
  changed: false,
  opts: null as ImpactOpts | null,
  info: null as ImpactInfo | null,
})

let pending: ((ok: boolean) => void) | null = null
// 每次弹出递增，丢弃已被取代的请求结果
let token = 0

// fetchImpact 查询对象的影响；webservice 模块未开启时证书没有可查询的站点
export async function fetchImpact(opts: Pick<ImpactOpts, 'kind' | 'key'>): Promise<ImpactInfo> {
  if (opts.kind === 'cert') {
    if (!moduleEnabled('webservice')) {
      return { ...fromCert({ revision: '' }), unavailable: ['webservice'] }
    }
    return fromCert(await api.get(certUrl(opts.key)))
  }
  const info = fromRefs(await api.get(refsUrl(opts.kind, opts.key)))
  // 站点的 contains 是找到的站点数，不是「随之一起删除」的子对象，不作为影响提示
  if (opts.kind === 'site') {
    info.contains = 0
  }
  return info
}

// 事件类型到名称的映射，来自通知模块的事件目录（名称随界面语言翻译），按语言缓存。
// 通知规则的影响只给出事件类型，列表展示时用它换成名称；请求失败时返回空映射且不缓存，下次重试
const eventNameCache = new Map<string, Promise<Record<string, string>>>()

export function eventTypeNames(lang: string): Promise<Record<string, string>> {
  let p = eventNameCache.get(lang)
  if (!p) {
    p = api
      .get<{ type: string; name: string }[]>('/api/notify/event-types')
      .then((list) => Object.fromEntries(list.map((e) => [e.type, e.name])))
      .catch(() => {
        eventNameCache.delete(lang)
        return {}
      })
    eventNameCache.set(lang, p)
  }
  return p
}

function finish(ok: boolean) {
  const r = pending
  pending = null
  impactState.visible = false
  impactState.loading = false
  impactState.busy = false
  r?.(ok)
}

async function load(opts: ImpactOpts, my: number) {
  let info: ImpactInfo | null = null
  let failed = false
  try {
    info = await fetchImpact(opts)
  } catch {
    failed = true
  }
  if (my !== token) {
    return
  }
  impactState.info = info
  impactState.failed = failed
  impactState.loading = false
  // 停用此前没有确认步骤：没有引用时直接继续，避免多余的弹窗
  if (!failed && info && opts.action === 'disable' && !opts.always && !hasImpact(info)) {
    finish(true)
  }
}

// confirmImpact 显示影响确认并等待用户选择；resolve(true) 表示可以继续删除或停用
export function confirmImpact(opts: ImpactOpts): Promise<boolean> {
  pending?.(false)
  const my = ++token
  return new Promise<boolean>((resolve) => {
    pending = resolve
    impactState.opts = opts
    impactState.info = null
    impactState.failed = false
    impactState.changed = false
    impactState.busy = false
    impactState.loading = true
    impactState.visible = true
    void load(opts, my)
  })
}

// answerImpact 处理用户的选择：确认时重新核对，配置已变化则更新列表并等待再次确认
export async function answerImpact(ok: boolean) {
  if (!ok) {
    finish(false)
    return
  }
  const opts = impactState.opts
  const shown = impactState.info
  // 无法核对时不阻塞原操作
  if (!opts || !shown || impactState.failed) {
    finish(true)
    return
  }
  const my = token
  impactState.busy = true
  let fresh: ImpactInfo
  try {
    fresh = await fetchImpact(opts)
  } catch {
    if (my === token) {
      finish(true)
    }
    return
  }
  if (my !== token) {
    return
  }
  if (fresh.revision !== shown.revision) {
    impactState.info = fresh
    impactState.changed = true
    impactState.busy = false
    return
  }
  finish(true)
}
