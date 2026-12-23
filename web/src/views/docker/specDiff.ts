// 容器重建前的变更摘要：比较编辑前后的配置，按镜像、端口、挂载、网络、权限、资源等分组列出新增、删除与修改。
// 环境变量只给键名与变更类型；命令、入口点与标签只说明「已修改」，不显示内容。纯函数。

export type ChangeKind = 'added' | 'removed' | 'changed'

export type ChangeArea = 'image' | 'ports' | 'mounts' | 'network' | 'permission' | 'resources' | 'env' | 'command' | 'labels' | 'restart' | 'other'

export interface SpecChange {
  area: ChangeArea
  kind: ChangeKind
  // 可显示的说明（端口、挂载路径、网络名、环境变量键名等）；敏感项为空
  item: string
}

interface PortLike {
  hostIp?: string
  host?: number | null
  container?: number | null
  proto?: string
}
interface MountLike {
  type?: string
  source?: string
  target?: string
  readOnly?: boolean
}
interface DeviceLike {
  host?: string
  container?: string
  perm?: string
}

export interface SpecLike {
  name?: string
  image?: string
  command?: string
  entrypoint?: string
  env?: string[]
  ports?: PortLike[]
  volumes?: MountLike[]
  network?: string
  networks?: string[]
  ip?: string
  aliases?: string[]
  dns?: string[]
  restart?: string
  restartMaxRetries?: number
  privileged?: boolean
  capAdd?: string[]
  capDrop?: string[]
  devices?: DeviceLike[]
  user?: string
  workdir?: string
  hostname?: string
  memoryMB?: number
  cpus?: number
  tty?: boolean
  stdinOpen?: boolean
  labels?: Record<string, string>
}

// setDiff 比较两个字符串集合：新增与删除
function setDiff(area: ChangeArea, a: string[], b: string[], out: SpecChange[]) {
  const sa = new Set(a)
  const sb = new Set(b)
  for (const x of b) {
    if (!sa.has(x)) {
      out.push({ area, kind: 'added', item: x })
    }
  }
  for (const x of a) {
    if (!sb.has(x)) {
      out.push({ area, kind: 'removed', item: x })
    }
  }
}

// keyedDiff 按键比较：同键值变化记为修改
function keyedDiff(area: ChangeArea, a: Map<string, string>, b: Map<string, string>, out: SpecChange[], showKey = true) {
  for (const [k, v] of b) {
    if (!a.has(k)) {
      out.push({ area, kind: 'added', item: showKey ? k : '' })
    } else if (a.get(k) !== v) {
      out.push({ area, kind: 'changed', item: showKey ? k : '' })
    }
  }
  for (const k of a.keys()) {
    if (!b.has(k)) {
      out.push({ area, kind: 'removed', item: showKey ? k : '' })
    }
  }
}

function scalar(area: ChangeArea, item: string, a: unknown, b: unknown, out: SpecChange[]) {
  const na = a ?? ''
  const nb = b ?? ''
  if (String(na) !== String(nb)) {
    out.push({ area, kind: na === '' || na === 0 || na === false ? 'added' : nb === '' || nb === 0 || nb === false ? 'removed' : 'changed', item })
  }
}

const portKey = (p: PortLike) => `${p.hostIp ? p.hostIp + ':' : ''}${p.host || ''}→${p.container}/${p.proto ?? 'tcp'}`
const mountKey = (m: MountLike) => `${m.source}→${m.target}${m.readOnly ? ':ro' : ''}`
const devKey = (d: DeviceLike) => `${d.host}:${d.container}:${d.perm ?? ''}`
const envMap = (list: string[] = []) => new Map(list.map((l) => (l.includes('=') ? [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)] : [l, ''])))

// specDiff 返回编辑前后的变更列表
export function specDiff(before: SpecLike, after: SpecLike): SpecChange[] {
  const out: SpecChange[] = []
  scalar('image', after.image ?? '', before.image, after.image, out)
  setDiff('ports', (before.ports ?? []).map(portKey), (after.ports ?? []).map(portKey), out)
  // 挂载以容器内路径为键：同一路径换了来源或读写方式记为修改
  const mb = new Map((before.volumes ?? []).map((m) => [m.target ?? '', mountKey(m)]))
  const ma = new Map((after.volumes ?? []).map((m) => [m.target ?? '', mountKey(m)]))
  keyedDiff('mounts', mb, ma, out)
  scalar('network', 'network', before.network, after.network, out)
  setDiff('network', before.networks ?? [], after.networks ?? [], out)
  scalar('network', 'ip', before.ip, after.ip, out)
  setDiff('network', (before.aliases ?? []).map((x) => 'alias ' + x), (after.aliases ?? []).map((x) => 'alias ' + x), out)
  setDiff('network', (before.dns ?? []).map((x) => 'dns ' + x), (after.dns ?? []).map((x) => 'dns ' + x), out)
  scalar('permission', 'privileged', !!before.privileged, !!after.privileged, out)
  setDiff('permission', (before.capAdd ?? []).map((x) => 'cap-add ' + x), (after.capAdd ?? []).map((x) => 'cap-add ' + x), out)
  setDiff('permission', (before.capDrop ?? []).map((x) => 'cap-drop ' + x), (after.capDrop ?? []).map((x) => 'cap-drop ' + x), out)
  setDiff('permission', (before.devices ?? []).map(devKey), (after.devices ?? []).map(devKey), out)
  scalar('permission', 'user', before.user, after.user, out)
  scalar('resources', 'memory', before.memoryMB ?? 0, after.memoryMB ?? 0, out)
  scalar('resources', 'cpus', before.cpus ?? 0, after.cpus ?? 0, out)
  // 环境变量只给键名，值不出现在摘要里
  keyedDiff('env', envMap(before.env), envMap(after.env), out)
  // 命令、入口点、标签可能含密钥：只说明已修改
  scalar('command', '', before.command, after.command, out)
  scalar('command', '', before.entrypoint, after.entrypoint, out)
  keyedDiff('labels', new Map(Object.entries(before.labels ?? {})), new Map(Object.entries(after.labels ?? {})), out, false)
  scalar('restart', after.restart ?? '', `${before.restart}/${before.restartMaxRetries ?? 0}`, `${after.restart}/${after.restartMaxRetries ?? 0}`, out)
  // 编辑时可以改名，后端重建时采用新名称；名称留空表示沿用原名
  if (after.name) {
    scalar('other', 'name', before.name, after.name, out)
  }
  scalar('other', 'workdir', before.workdir, after.workdir, out)
  scalar('other', 'hostname', before.hostname, after.hostname, out)
  scalar('other', 'tty', !!before.tty, !!after.tty, out)
  scalar('other', 'stdin', !!before.stdinOpen, !!after.stdinOpen, out)
  for (const c of out) {
    // 命令与标签一律不显示具体内容
    if (c.area === 'command' || c.area === 'labels') {
      c.item = ''
    }
  }
  return out
}

// AREA_ORDER 摘要里各组的展示顺序
export const AREA_ORDER: ChangeArea[] = ['image', 'ports', 'mounts', 'network', 'permission', 'resources', 'env', 'command', 'labels', 'restart', 'other']

// groupChanges 按展示顺序分组
export function groupChanges(list: SpecChange[]): { area: ChangeArea; items: SpecChange[] }[] {
  return AREA_ORDER.map((area) => ({ area, items: list.filter((c) => c.area === area) })).filter((g) => g.items.length)
}

// composeProjectOf 从容器标签取 Compose 项目名
export function composeProjectOf(labels: Record<string, string> | undefined): string {
  return labels?.['com.docker.compose.project'] ?? ''
}
