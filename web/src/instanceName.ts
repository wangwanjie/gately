// 实例别名：浏览器标签标题带上服务器名称（概览页可修改，未设置时为主机名），
// 同时打开多台 Gately 时，同名页面的标签也能分清是哪台主机。
import { ref } from 'vue'

// instanceName 为当前实例的服务器名称，来自 /api/session 的 serverName；未读取或未登录时为空
export const instanceName = ref('')

// MAX_TITLE_NAME 为标题中别名的最大显示长度，过长时截断，避免挤掉页面名称
export const MAX_TITLE_NAME = 24

// shortName 去掉首尾空白并按字符（含中文、表情）截断，超长时以省略号结尾
export function shortName(name: string, max = MAX_TITLE_NAME): string {
  const chars = [...name.trim()]
  if (chars.length <= max) {
    return chars.join('')
  }
  return chars.slice(0, Math.max(1, max - 1)).join('') + '…'
}

// pageTitle 组合浏览器标签标题：页面名称 - 服务器名称 - Gately；缺少的部分省略
export function pageTitle(page: string, name: string): string {
  const parts = [page.trim(), shortName(name)].filter(Boolean)
  parts.push('Gately')
  return parts.join(' - ')
}
