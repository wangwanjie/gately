// useDNSCreds 提供页面共用的已保存 DNS 服务商凭据列表（issue #217）：DDNS、证书页与快速建站向导读取同一份，
// 凭据管理对话框修改后调用 set 刷新。只读账号同样可以读取（密钥已脱敏）。
import { ref } from 'vue'
import { api } from '../api'
import { DNSCREDS_API, type DNSCredential } from '../dnscreds'

const list = ref<DNSCredential[]>([])
const loaded = ref(false)

export function useDNSCreds() {
  // load 读取凭据列表；没有 dnscreds 读权限（例如受限令牌）时按没有已保存凭据处理
  async function load(): Promise<DNSCredential[]> {
    try {
      list.value = (await api.get<DNSCredential[] | null>(DNSCREDS_API)) ?? []
    } catch {
      list.value = []
    }
    loaded.value = true
    return list.value
  }
  function set(next: DNSCredential[]) {
    list.value = next
    loaded.value = true
  }
  function find(key: string | undefined) {
    return key ? list.value.find((c) => c.key === key) : undefined
  }
  return { list, loaded, load, set, find }
}
