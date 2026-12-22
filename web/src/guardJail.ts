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
