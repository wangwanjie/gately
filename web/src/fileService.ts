// WebDAV、FTP、SMB 服务页共用的纯函数：服务状态与客户端连接地址。
// 不依赖 Vue，便于在 node --test 中直接测试（tests/fileService.test.mjs）。

export type FileServiceKind = 'webdav' | 'ftp' | 'smb'

// ServiceState 为服务页的状态徽标：type 对应 StatusBadge，key 为文案键后缀（<模块>.<key> 或 common.running）
export interface ServiceState {
  type: 'off' | 'error' | 'running' | 'warn'
  key: 'statusOff' | 'statusError' | 'running' | 'statusNotRunning'
}

// serviceState 按已保存的启用状态、最近一次错误与运行状态给出徽标；以已保存的配置为准，不随表单未保存的修改变化
export function serviceState(savedEnable: boolean, error: string, running: boolean): ServiceState {
  if (!savedEnable) {
    return { type: 'off', key: 'statusOff' }
  }
  if (error) {
    return { type: 'error', key: 'statusError' }
  }
  if (running) {
    return { type: 'running', key: 'running' }
  }
  return { type: 'warn', key: 'statusNotRunning' }
}

// SavedListen 为已保存的监听设置：tls 为 WebDAV 的 HTTPS 开关，tlsMode 为 FTP 的加密方式（2 为隐式 FTPS）
export interface SavedListen {
  listenIp: string
  port: number
  tls?: boolean
  tlsMode?: number
}

// hostFor 返回连接地址中的主机（URL 形式，IPv6 带方括号、区域标识的 % 转义为 %25）：
// 监听具体地址时用该地址，监听全部地址时用当前访问管理界面的主机名
export function hostFor(listenIp: string, pageHost: string): string {
  const ip = (listenIp ?? '').trim()
  const h = (ip && ip !== '0.0.0.0' && ip !== '::' && ip !== '[::]' ? ip : pageHost).replace(/^\[|\]$/g, '')
  return h.includes(':') ? `[${h.replace(/%/g, '%25')}]` : h
}

// serviceAddress 返回客户端连接本服务的地址，端口无效时返回空串。
// SMB 的共享地址按共享逐条列出，这里只给出服务根地址
export function serviceAddress(kind: FileServiceKind, s: SavedListen | undefined, pageHost: string): string {
  if (!s || !(s.port >= 1 && s.port <= 65535)) {
    return ''
  }
  const host = hostFor(s.listenIp, pageHost)
  switch (kind) {
    case 'webdav': {
      const https = !!s.tls
      const port = (https && s.port === 443) || (!https && s.port === 80) ? '' : `:${s.port}`
      return `${https ? 'https' : 'http'}://${host}${port}/`
    }
    case 'ftp': {
      const implicit = s.tlsMode === 2
      const def = implicit ? 990 : 21
      return `${implicit ? 'ftps' : 'ftp'}://${host}${s.port === def ? '' : `:${s.port}`}`
    }
    default:
      return `smb://${host}${s.port === 445 ? '' : `:${s.port}`}`
  }
}
