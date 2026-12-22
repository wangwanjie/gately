// 连接编辑表单的纯函数：高级设置的改动判断。与 Vue 无关，便于单测。
import type { ConnType } from './types'

// AdvancedInput 为判断高级字段是否改动所需的表单值（只取用到的字段，便于测试构造）
export interface AdvancedInput {
  type: ConnType
  ssh: { workDir: string; timeout: number; keepAlive: number; proxy: { enabled: boolean } }
  telnet: { timeout: number; proxy: { enabled: boolean } }
  local: { workDir: string }
  // envRows 为本机连接的环境变量行，只计入填写了变量名的行
  envRows: { k: string; v: string }[]
  // quickText 为快速访问目录输入框的原文（每行一个目录）
  quickText: string
}

// 高级字段的默认值，与 types.ts 的 emptyConn 保持一致
const SSH_TIMEOUT = 15
const SSH_KEEPALIVE = 60
const TELNET_TIMEOUT = 15

// connAdvancedDiffs 返回当前连接类型下每个高级字段是否与默认值不同，配合 useAdvancedFields 计数：
// 有改动时打开编辑框默认展开高级设置，收起时在开关上提示改动数量，避免用户以为没有设置。
export function connAdvancedDiffs(f: AdvancedInput): boolean[] {
  const quick = f.quickText.split('\n').some((s) => s.trim() !== '')
  if (f.type === 'ssh') {
    return [
      f.ssh.workDir.trim() !== '',
      f.ssh.timeout !== SSH_TIMEOUT,
      f.ssh.keepAlive !== SSH_KEEPALIVE,
      f.ssh.proxy.enabled,
      quick,
    ]
  }
  if (f.type === 'telnet') {
    return [f.telnet.timeout !== TELNET_TIMEOUT, f.telnet.proxy.enabled]
  }
  return [f.local.workDir.trim() !== '', f.envRows.some((r) => r.k.trim() !== ''), quick]
}
