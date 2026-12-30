import { onBeforeUnmount, onMounted, type Ref } from 'vue'
import { snugPadding } from '../logView'

// useSnugScroll 让固定高度的滚动区在内容只超出几像素时不出现滚动条，见 snugPadding。
// box 为滚动容器（上下内边距相同），inner 为其中包住全部内容的容器。
export function useSnugScroll(box: Ref<HTMLElement | undefined>, inner: Ref<HTMLElement | undefined>) {
  let observer: ResizeObserver | undefined

  function update() {
    const b = box.value
    const c = inner.value
    // 被 KeepAlive 移出页面或隐藏时没有尺寸，保持原样
    if (!b || !c || !b.clientHeight) {
      return
    }
    // 上内边距不会被改动，以它为准；offsetHeight 与 clientHeight 之差是边框与横向滚动条
    const base = parseFloat(getComputedStyle(b).paddingTop) || 0
    const avail = b.getBoundingClientRect().height - (b.offsetHeight - b.clientHeight)
    const pad = snugPadding(c.getBoundingClientRect().height, avail, base)
    b.style.paddingBottom = pad === null ? '' : `${pad}px`
  }

  onMounted(() => {
    if (!box.value || !inner.value || typeof ResizeObserver === 'undefined') {
      return
    }
    observer = new ResizeObserver(update)
    // 观察边框盒：改内边距不改变它，不会触发自身
    observer.observe(box.value, { box: 'border-box' })
    observer.observe(inner.value)
  })
  onBeforeUnmount(() => observer?.disconnect())
}
