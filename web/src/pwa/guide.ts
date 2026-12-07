// 「安装为应用」的引导方式判断：纯函数，不依赖页面环境，便于测试。

/**
 * 安装引导方式：
 *   prompt      可直接弹出浏览器的安装确认（Chrome、Edge 等 Chromium 系浏览器）
 *   ios         iPhone/iPad：分享菜单 →「添加到主屏幕」
 *   macSafari   macOS Safari：「文件」→「添加到程序坞」
 *   insecure    经 HTTP 访问：浏览器只允许 HTTPS 页面（及本机 localhost）安装
 *   unsupported 浏览器不支持安装网页应用（如 Firefox 桌面版）
 *   menu        其他情况：从浏览器菜单安装，或已经安装过
 */
export type InstallGuide = 'prompt' | 'ios' | 'macSafari' | 'insecure' | 'unsupported' | 'menu'

export interface InstallEnv {
  secure: boolean
  canPrompt: boolean
  userAgent: string
  platform: string
  maxTouchPoints: number
}

/** installGuide 按浏览器环境决定安装引导方式。 */
export function installGuide(env: InstallEnv): InstallGuide {
  const ua = env.userAgent
  // iPadOS 13 起默认以桌面版 Safari 的身份访问，平台报告为 MacIntel，靠触控点数区分
  const ios = /iPad|iPhone|iPod/.test(ua) || (env.platform === 'MacIntel' && env.maxTouchPoints > 1)
  if (!env.secure) {
    return 'insecure'
  }
  if (env.canPrompt) {
    return 'prompt'
  }
  if (ios) {
    return 'ios'
  }
  const chromium = /Chrome\/|Chromium\/|Edg\//.test(ua)
  if (/Macintosh/.test(ua) && /Safari\//.test(ua) && !chromium && !/Firefox\//.test(ua)) {
    return 'macSafari'
  }
  if (/Firefox\//.test(ua) && !/Android/.test(ua)) {
    return 'unsupported'
  }
  return 'menu'
}
