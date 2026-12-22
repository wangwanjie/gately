import { defineAsyncComponent, ref, shallowRef, watch, type Component } from 'vue'

// useLazyDialog 让页面上「点击才打开」的编辑弹窗按需加载：弹窗组件单独成块，第一次调用 open 时才下载并挂载，
// 页面首屏的脚本体积不包含弹窗。弹窗组件通过 defineExpose 暴露 open 等方法；其他方法用 ready() 取到实例后调用。
// 用法：
//   const client = useLazyDialog<{ open: (c?: Client, copy?: boolean) => void }>(() => import('../components/frp/FrpClientDialog.vue'))
//   <component :is="client.component" v-if="client.mounted.value" :ref="client.bind" ... />
//   client.open(c, true)

// OpenArgs 取出弹窗 open 方法的参数类型，没有 open 方法时为 never
type OpenArgs<T> = T extends { open: (...a: infer A) => unknown } ? A : never

export function useLazyDialog<T extends object>(loader: () => Promise<{ default: Component }>) {
  const component = defineAsyncComponent(loader)
  // mounted 为弹窗是否已挂载（第一次 open 后一直保留，之后打开不再重新加载）
  const mounted = ref(false)
  const inst = shallowRef<T>()

  // bind 作为模板的函数 ref，记录弹窗组件实例
  function bind(el: unknown) {
    inst.value = (el ?? undefined) as T | undefined
  }

  // ready 等待弹窗组件加载并挂载完成
  function ready(): Promise<T> {
    mounted.value = true
    if (inst.value) {
      return Promise.resolve(inst.value)
    }
    return new Promise((resolve) => {
      const stop = watch(inst, (v) => {
        if (v) {
          stop()
          resolve(v)
        }
      })
    })
  }

  async function open(...args: OpenArgs<T>) {
    const d = (await ready()) as unknown as { open: (...a: OpenArgs<T>) => unknown }
    d.open(...args)
  }

  return { component, mounted, bind, open, ready }
}
