// 页面轮询数据的新鲜度：记录最后成功刷新时间，超过两个轮询周期标记延迟；
// 浏览器从离线恢复时立即调用 refresh 刷新一次。需在 setup 中同步调用。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { freshness } from '../freshness'

export function useFreshness(intervalMs: number, refresh?: () => unknown) {
  const lastOk = ref(0)
  const now = ref(Date.now())
  const online = ref(typeof navigator === 'undefined' ? true : navigator.onLine !== false)
  let timer: number | undefined

  // markOk 在每次成功取得数据后调用
  function markOk() {
    lastOk.value = Date.now()
    now.value = lastOk.value
  }

  function onOnline() {
    online.value = true
    now.value = Date.now()
    if (refresh) {
      void Promise.resolve()
        .then(refresh)
        .catch(() => undefined)
    }
  }

  function onOffline() {
    online.value = false
  }

  onMounted(() => {
    window.addEventListener('online', onOnline)
    window.addEventListener('offline', onOffline)
    // 每秒更新一次当前时间，延迟标记与已过去的秒数随之刷新
    timer = window.setInterval(() => {
      now.value = Date.now()
    }, 1000)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('online', onOnline)
    window.removeEventListener('offline', onOffline)
    window.clearInterval(timer)
  })

  const state = computed(() => freshness(lastOk.value, now.value, intervalMs, online.value))
  return { lastOk, state, markOk, intervalMs }
}
