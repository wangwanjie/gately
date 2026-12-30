// 入侵防护日志规则编辑表单的纯函数（供 Guard.vue 与单元测试使用），与后端 guard.Jail 的校验一致。

// jailNeedsTarget 返回该来源是否必须填写目标：文件路径、服务单元名、命令或容器名
export function jailNeedsTarget(source: string): boolean {
  return source === 'file' || source === 'journal' || source === 'command' || source === 'docker'
}

// jailNeedsFilter 返回该来源是否至少需要一条过滤规则；事件来源可不填（统计全部事件），Web 与 TLS 规则不用过滤规则
export function jailNeedsFilter(source: string): boolean {
  return jailNeedsTarget(source)
}

interface JailAdvanced {
  source: string
  ignore: string
}

// jailAdvancedDiffs 返回高级设置（忽略规则 / 忽略路径）是否已填写；TLS 规则没有忽略规则，残留值不计入
export function jailAdvancedDiffs(j: JailAdvanced): boolean[] {
  return [j.source !== 'tls' && j.ignore.trim() !== '']
}

// jailCanTest 返回规则编辑框里的「测试」按钮是否可用：
// 至少填写一行样例，且除 Web 路径探测和内部事件外需要填写过滤规则（这两类规则允许留空匹配全部）。
export function jailCanTest(source: string, filter: string, lines: string): boolean {
  if (lines.trim() === '') {
    return false
  }
  return source === 'web' || source === 'event' || filter.trim() !== ''
}

// jailFilterHelpKey 返回匹配规则输入框下方的说明文案键，内部事件来源使用关键词 / 字段=关键词提示而非 <HOST> 正则说明。
export function jailFilterHelpKey(source: string): string {
  return source === 'event' ? 'guard.jail.filterEventHelp' : 'guard.jail.filterHelp'
}

// jailIgnoreHelpKey 返回排除规则输入框下方的说明文案键。
export function jailIgnoreHelpKey(source: string): string {
  return source === 'event' ? 'guard.jail.ignoreEventHelp' : 'guard.jail.ignoreHelp'
}

// jailTestLabelKey 与 jailTestPlaceholderKey 返回规则测试区域的标签和占位符文案键。
export function jailTestLabelKey(source: string): string {
  switch (source) {
    case 'web':
      return 'guard.jail.testPaths'
    case 'tls':
      return 'guard.jail.testReasons'
    case 'event':
      return 'guard.jail.testEventLines'
    default:
      return 'guard.jail.testLines'
  }
}

export function jailTestPlaceholderKey(source: string): string {
  switch (source) {
    case 'web':
      return 'guard.jail.testPathsPlaceholder'
    case 'tls':
      return 'guard.jail.testReasonsPlaceholder'
    case 'event':
      return 'guard.jail.testEventPlaceholder'
    default:
      return 'guard.jail.testPlaceholder'
  }
}

// jailIsObserve 返回规则是否处于观察模式（缺省或未开启均为 false）。
export function jailIsObserve(j: { observe?: boolean }): boolean {
  return Boolean(j.observe)
}

// jailKeepsRules 返回切换来源时能否保留已填写的目标、过滤规则与排除规则：
// 日志类来源（文件、systemd、命令、容器）都用正则，可以保留；事件条件、路径规则与 TLS 原因类别的写法各不相同，需要清空。
export function jailKeepsRules(prev: string, next: string): boolean {
  return prev === next || (jailNeedsTarget(prev) && jailNeedsTarget(next))
}
