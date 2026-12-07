// 构建期生成 Service Worker：从 index.html 收集首屏资源作为预缓存清单，并按内容生成版本号。
// 供 vite.config.ts 的 gately-pwa 插件与测试使用，不打包进前端。

/** 离线页用到、需要随 Service Worker 一起预缓存的根目录文件（offline.html 与 offline.js 由 Service Worker 自己保证缓存）。 */
export const OFFLINE_EXTRA = ['favicon.svg']

/** precacheFromIndex 返回 index.html 引用的 assets/ 下的文件（相对路径，去重并保持出现顺序）。 */
export function precacheFromIndex(html: string): string[] {
  const out: string[] = []
  const re = /\s(?:src|href)="\.?\/?(assets\/[^"?#]+)"/g
  let m: RegExpExecArray | null
  while ((m = re.exec(html)) !== null) {
    if (!out.includes(m[1])) {
      out.push(m[1])
    }
  }
  return out
}

/** renderServiceWorker 把版本号与预缓存清单填入 Service Worker 模板。 */
export function renderServiceWorker(template: string, version: string, precache: string[]): string {
  if (!template.includes('__GATELY_SW_VERSION__') || !template.includes('__GATELY_SW_PRECACHE__')) {
    throw new Error('Service Worker 模板缺少占位符')
  }
  return template.replace("'__GATELY_SW_VERSION__'", JSON.stringify(version)).replace('__GATELY_SW_PRECACHE__', JSON.stringify(precache))
}
