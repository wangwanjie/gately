// 登录后的会话检查：登录接口返回成功只说明账号验证通过，会话 Cookie 还要被浏览器保存、并在之后的请求中送达服务端才算登录。
// 中间的反向代理剥掉 Cookie、浏览器拒绝保存 Cookie（被禁用，或经 HTTP 打开却收到只限 HTTPS 的 Cookie）时，
// 下一个请求仍是 401，路由守卫把页面带回登录页，看起来就是“输对密码没有任何反应”。登录页据此给出说明。

/**
 * 带着当前 Cookie 请求一次会话接口，返回登录状态是否有效。只有明确的 401 才算无效；
 * 网络错误与其他状态码交给进入管理界面后的请求处理，不误报。
 */
export async function sessionActive(): Promise<boolean> {
  try {
    const resp = await fetch('/api/session', { credentials: 'same-origin', cache: 'no-store' })
    return resp.status !== 401
  } catch {
    return true
  }
}

/** 会话没有生效时要检查的项目，对应 login.json 的 sessionLost* 文案。http 项只在经 HTTP 打开时出现。 */
export type SessionHint = 'sessionLostProxy' | 'sessionLostHttp' | 'sessionLostBrowser' | 'sessionLostDirect'

export function sessionHints(protocol: string): SessionHint[] {
  const list: SessionHint[] = ['sessionLostProxy']
  if (protocol === 'http:') {
    list.push('sessionLostHttp')
  }
  list.push('sessionLostBrowser', 'sessionLostDirect')
  return list
}
