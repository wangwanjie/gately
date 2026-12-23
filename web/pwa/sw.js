// Gately 管理界面的 Service Worker（PWA）。构建时由 vite.config.ts 的 gately-pwa 插件填入版本号与预缓存清单，输出为 dist/sw.js。
//
// 只接管以下几类请求，其余（非导航的接口请求、WebSocket、事件流、应用图标等）一律不经过这里，保持与没有 Service Worker 时完全一致：
//   0. 接口地址的整页导航（第三方登录发起与回调、下载链接等）：原样返回导航预加载的响应，没有预加载时只请求一次网络，
//      失败不重试、不缓存、不返回离线页。开启导航预加载后若不调用 respondWith，浏览器会丢弃预加载响应再发一次请求，
//      第三方登录的一次性 state 因此被消费两次（issue #215）。
//   1. 页面导航：始终走网络，取不到（断网、Gately 未运行或正在重启）时返回离线页，离线页恢复连接后自动刷新；
//      页面本身不缓存，保证登录状态、安全入口与升级后的新页面都以服务端为准。
//   2. assets/ 下的构建产物：文件名带内容哈希、内容不会变，缓存优先，打开速度不受网络往返影响。
//   3. 离线页引用的 offline.js 与 favicon.svg：网络优先，断网时用预缓存的版本。
// 缓存名带作用域与版本号，升级 Gately 后新版本激活时删除本作用域的旧缓存；同一域名下不同路径前缀的实例互不影响。

const VERSION = '__GATELY_SW_VERSION__'
// 安装时预缓存的文件（相对作用域）：首屏脚本与样式、离线页及其脚本和图标
const PRECACHE = __GATELY_SW_PRECACHE__
// 离线页（相对作用域）
const OFFLINE_PAGE = 'offline.html'
// 离线页引用的文件：优先走网络，网络不通时用预缓存的版本，离线页才能正常显示
const OFFLINE_FILES = ['offline.js', 'favicon.svg']

const scope = new URL(self.registration.scope)
const CACHE_PREFIX = 'gately|' + scope.pathname + '|'
const CACHE = CACHE_PREFIX + VERSION

self.addEventListener('install', (event) => {
  event.waitUntil(
    (async () => {
      const cache = await caches.open(CACHE)
      // 离线页必须缓存成功，否则本次安装失败、继续使用旧版本；首屏资源尽力缓存，个别失败不影响安装
      await cache.addAll([OFFLINE_PAGE, 'offline.js'].map((p) => new URL(p, scope).href))
      await Promise.all(
        PRECACHE.map((p) =>
          cache.add(new URL(p, scope).href).catch(() => undefined),
        ),
      )
      // 构建产物都带哈希，新旧版本的文件互不冲突，直接接管即可，无需等旧页面全部关闭
      await self.skipWaiting()
    })(),
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    (async () => {
      const names = await caches.keys()
      await Promise.all(names.filter((n) => n.startsWith(CACHE_PREFIX) && n !== CACHE).map((n) => caches.delete(n)))
      // 导航预加载：Service Worker 启动的同时浏览器就开始请求页面，不因启动 Service Worker 而变慢
      if (self.registration.navigationPreload) {
        await self.registration.navigationPreload.enable()
      }
      await self.clients.claim()
    })(),
  )
})

self.addEventListener('fetch', (event) => {
  const req = event.request
  if (req.method !== 'GET') {
    return
  }
  const url = new URL(req.url)
  if (url.origin !== scope.origin || !url.pathname.startsWith(scope.pathname)) {
    return
  }
  const rel = url.pathname.slice(scope.pathname.length)
  if (req.mode === 'navigate') {
    // 接口地址（第三方登录、下载链接等）复用预加载响应，保证每次导航只请求一次
    if (rel.startsWith('api/')) {
      event.respondWith(apiNavigate(event))
      return
    }
    event.respondWith(navigate(event))
    return
  }
  if (rel.startsWith('assets/')) {
    event.respondWith(asset(req))
  } else if (OFFLINE_FILES.includes(rel)) {
    event.respondWith(networkFirst(req))
  }
})

// navigate 优先返回网络上的页面，网络失败时返回离线页。
async function navigate(event) {
  try {
    const preload = await event.preloadResponse
    if (preload) {
      return preload
    }
    return await fetch(event.request)
  } catch (err) {
    const cache = await caches.open(CACHE)
    const offline = await cache.match(new URL(OFFLINE_PAGE, scope).href)
    if (offline) {
      return offline
    }
    throw err
  }
}

// apiNavigate 返回导航预加载的响应，没有预加载时请求一次网络；失败直接抛出，不重试（回调等请求只能用一次）。
async function apiNavigate(event) {
  const preload = await event.preloadResponse
  if (preload) {
    return preload
  }
  return fetch(event.request)
}

// networkFirst 优先取网络，失败时返回预缓存中同名文件（忽略查询参数，如图标签名 k）。
async function networkFirst(req) {
  try {
    return await fetch(req)
  } catch (err) {
    const hit = await caches.open(CACHE).then((c) => c.match(req, { ignoreSearch: true }))
    if (hit) {
      return hit
    }
    throw err
  }
}

// asset 缓存优先；未缓存时取网络，成功的同源响应写入缓存。
async function asset(req) {
  const cache = await caches.open(CACHE)
  const hit = await cache.match(req)
  if (hit) {
    return hit
  }
  const res = await fetch(req)
  if (res.ok && res.type === 'basic') {
    cache.put(req, res.clone()).catch(() => undefined)
  }
  return res
}
