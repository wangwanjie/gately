// 弹出层与视口边缘的留白。
// Element Plus 生成的 preventOverflow 修饰器把视口边距写死为 0，下拉菜单、气泡在手机上会贴住屏幕边缘；
// 它允许通过 popperOptions.modifiers 追加同名修饰器（Popper 按名称合并，后者覆盖前者），
// 这里在注册组件时把带 popperOptions 属性的组件默认值改成带边距的版本，全站一次生效，单处传入的 popperOptions 仍然优先。

// VIEWPORT_PADDING 为弹出层与视口四边的最小距离（px）
export const VIEWPORT_PADDING = 8

interface Modifier {
  name: string
  options?: Record<string, unknown>
}

interface PopperOptions {
  modifiers?: Modifier[]
  [key: string]: unknown
}

// withViewportPadding 返回追加了视口边距修饰器的 popperOptions；调用方已自带同名修饰器时保留调用方的设置
export function withViewportPadding(options: PopperOptions | undefined, padding = VIEWPORT_PADDING): PopperOptions {
  const base: PopperOptions = { ...(options ?? {}) }
  const own = base.modifiers ?? []
  const names = new Set(own.map((m) => m.name))
  const extra: Modifier[] = []
  if (!names.has('preventOverflow')) {
    extra.push({ name: 'preventOverflow', options: { padding } })
  }
  if (!names.has('flip')) {
    extra.push({ name: 'flip', options: { padding } })
  }
  base.modifiers = [...extra, ...own]
  return base
}

interface PropDef {
  default?: unknown
  [key: string]: unknown
}

interface WithProps {
  props?: Record<string, unknown>
}

// 已处理过的属性定义：不同组件可能共用同一个 popperOptions 定义对象，只包装一次
const patched = new WeakSet<object>()

// applyViewportPadding 修改组件 popperOptions 属性的默认值，返回实际修改的组件数
export function applyViewportPadding(components: unknown[], padding = VIEWPORT_PADDING): number {
  let n = 0
  for (const c of components) {
    const props = (c as WithProps)?.props
    const def = props?.popperOptions as PropDef | undefined
    if (!def || typeof def !== 'object' || patched.has(def)) {
      continue
    }
    const orig = def.default
    // 属性默认值是工厂函数时（对象类型必须如此）在其结果上追加；没有默认值时从空对象开始
    def.default = () => withViewportPadding(typeof orig === 'function' ? (orig as () => PopperOptions)() : (orig as PopperOptions | undefined), padding)
    patched.add(def)
    n++
  }
  return n
}
