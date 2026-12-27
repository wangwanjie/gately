// 滚动条占位宽度：不同浏览器、系统设置与输入设备下，滚动条可能占位（自绘、经典样式）也可能浮在内容上（触屏、覆盖式），
// CSS 无法直接得知，这里实测后写入 --g-scrollbar-size，供 style.css 抵消占位；覆盖式时为 0，布局与没有滚动条时一致。

// measureScrollbar 返回当前环境里滚动条占用的像素宽度，覆盖式滚动条返回 0。
export function measureScrollbar(doc: Document = document): number {
  const probe = doc.createElement('div')
  probe.style.cssText = 'position:absolute;top:-999px;width:60px;height:60px;overflow:scroll;visibility:hidden'
  doc.body.appendChild(probe)
  const size = probe.offsetWidth - probe.clientWidth
  probe.remove()
  return Math.max(0, size)
}

function sync() {
  document.documentElement.style.setProperty('--g-scrollbar-size', `${measureScrollbar()}px`)
}

// installScrollbar 在应用挂载前调用一次；接上或拔掉鼠标、窗口尺寸变化（含切换设备模拟、缩放）后重新测量。
export function installScrollbar() {
  sync()
  window.matchMedia('(hover: hover) and (pointer: fine)').addEventListener('change', sync)
  let timer: ReturnType<typeof setTimeout> | undefined
  window.addEventListener('resize', () => {
    clearTimeout(timer)
    timer = setTimeout(sync, 200)
  })
}
