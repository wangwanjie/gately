import { accessPort, type AccessListener } from './siteUrl.ts'

// echHttpsRecord 拼出发布 ECH 配置用的 HTTPS 记录示例。
// SvcParam 按键号升序：alpn(1)、port(3)、ech(5)；访客连接的端口不是 443 时带 port=，开启 HTTP/3 时 alpn 含 h3。
export function echHttpsRecord(host: string, configList: string, l: AccessListener & { http3?: boolean }): string {
  const alpn = l.http3 ? 'h3,h2,http/1.1' : 'h2,http/1.1'
  const port = accessPort(l)
  const portParam = port && port !== 443 ? ` port=${port}` : ''
  return `${host}. 300 IN HTTPS 1 . alpn="${alpn}"${portParam} ech="${configList}"`
}
