// PWA：注册 Service Worker（静态资源缓存与离线页，见 pwa/sw.js），记录浏览器的安装时机，并判断「安装为应用」该怎样引导。
import { reactive } from 'vue'
import { withBase } from '../basePath'
import { installGuide, type InstallGuide } from './guide'

export type { InstallGuide }

/** Chromium 系浏览器的安装提示事件（标准库尚无类型）。 */
interface BeforeInstallPromptEvent extends Event {
  prompt(): Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>
}

/** 当前是否以已安装应用的方式打开（独立窗口、全屏等），此时不再显示安装入口。 */
function detectStandalone(): boolean {
  const modes = ['standalone', 'fullscreen', 'minimal-ui', 'window-controls-overlay']
  if (modes.some((m) => window.matchMedia(`(display-mode: ${m})`).matches)) {
    return true
  }
  // iOS 主屏幕打开的网页应用
  return (navigator as Navigator & { standalone?: boolean }).standalone === true
}

export const pwaState = reactive({
  /** 浏览器给出的安装提示事件，可用时才能直接弹出安装确认 */
  deferred: null as BeforeInstallPromptEvent | null,
  standalone: detectStandalone(),
})

/** currentGuide 返回当前浏览器的安装引导方式。 */
export function currentGuide(): InstallGuide {
  return installGuide({
    secure: window.isSecureContext,
    canPrompt: !!pwaState.deferred,
    userAgent: navigator.userAgent,
    platform: navigator.platform,
    maxTouchPoints: navigator.maxTouchPoints || 0,
  })
}

/** promptInstall 弹出浏览器的安装确认，返回用户是否同意安装；安装提示事件只能使用一次。 */
export async function promptInstall(): Promise<boolean> {
  const ev = pwaState.deferred
  if (!ev) {
    return false
  }
  pwaState.deferred = null
  await ev.prompt()
  const choice = await ev.userChoice
  return choice.outcome === 'accepted'
}

/** setupPWA 在页面启动时调用：记录安装提示事件，并注册 Service Worker。 */
export function setupPWA() {
  // 安装提示事件可能在页面挂载前触发，先保存下来，由用户菜单里的「安装为应用」使用；
  // 阻止默认行为，手机上不自动弹出安装横幅，打扰日常管理
  window.addEventListener('beforeinstallprompt', (e) => {
    e.preventDefault()
    pwaState.deferred = e as BeforeInstallPromptEvent
  })
  window.addEventListener('appinstalled', () => {
    pwaState.deferred = null
  })
  window.matchMedia('(display-mode: standalone)').addEventListener('change', () => {
    pwaState.standalone = detectStandalone()
  })

  // Service Worker 只能在安全上下文（HTTPS 或本机）中注册；开发服务器没有构建出的 sw.js
  if (import.meta.env.DEV || !window.isSecureContext || !('serviceWorker' in navigator)) {
    return
  }
  // 注册放到页面加载完成之后，不与首屏资源争抢带宽；经飞牛统一网关访问时脚本与作用域都在路径前缀下
  const register = () => {
    navigator.serviceWorker.register(withBase('/sw.js'), { scope: withBase('/'), updateViaCache: 'none' }).catch((err) => {
      console.warn('Service Worker 注册失败', err)
    })
  }
  if (document.readyState === 'complete') {
    register()
  } else {
    window.addEventListener('load', register, { once: true })
  }
}
