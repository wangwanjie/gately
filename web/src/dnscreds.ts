// DNS 服务商凭据（issue #217）：DDNS 任务与证书共用的已保存凭据的类型与纯函数，
// 供凭据管理对话框、凭据来源选择器与单元测试使用。
import type { ProviderMeta } from './ddns'

export interface DNSCredentialUser {
  // module 为引用方模块：ddns 或 ssl
  module: string
  key: string
  name: string
}

export interface DNSCredential {
  key: string
  name: string
  provider: string
  credentials: { id: string; secret: string; extra?: Record<string, string> }
  remark: string
  enable: boolean
  // users 为引用该凭据的任务与证书，只在接口输出中出现
  users?: DNSCredentialUser[]
}

// CredMode 为编辑表单中凭据的来源：已保存的凭据或就地填写
export type CredMode = 'saved' | 'inline'

export const DNSCREDS_API = '/api/dnscreds/credentials'

export function emptyDNSCredential(provider = 'alidns'): DNSCredential {
  return { key: '', name: '', provider, credentials: { id: '', secret: '' }, remark: '', enable: true }
}

// usableCreds 返回可用于当前场景的凭据：证书只能用支持 ACME DNS 验证的服务商
export function usableCreds(list: DNSCredential[], providers: ProviderMeta[], acme: boolean): DNSCredential[] {
  if (!acme) {
    return list
  }
  const ok = new Set(providers.filter((p) => p.supportsAcme).map((p) => p.name))
  return list.filter((c) => ok.has(c.provider))
}

// initialCred 返回打开编辑框时凭据来源的初始状态：已引用凭据的沿用；新建的条目在有可用凭据时默认选第一份，
// 免得每次都重新填写；没有可用凭据或编辑已有的就地凭据时为就地填写。
export function initialCred(credentialKey: string | undefined, isNew: boolean, usable: DNSCredential[]): { mode: CredMode; key: string } {
  if (credentialKey) {
    return { mode: 'saved', key: credentialKey }
  }
  if (isNew && usable.length) {
    return { mode: 'saved', key: usable[0].key }
  }
  return { mode: 'inline', key: '' }
}

// suggestName 为「存为常用凭据」生成默认名称：服务商名称，重名时加序号
export function suggestName(providerTitle: string, taken: string[]): string {
  const used = new Set(taken.map((n) => n.toLowerCase()))
  if (!used.has(providerTitle.toLowerCase())) {
    return providerTitle
  }
  for (let i = 2; ; i++) {
    const name = `${providerTitle} ${i}`
    if (!used.has(name.toLowerCase())) {
      return name
    }
  }
}
