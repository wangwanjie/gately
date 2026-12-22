import { computed, ref } from 'vue'
import { countChanged, needsReveal } from '../advancedFields'

// useAdvancedFields 管理编辑表单的「高级设置」折叠区（配合 AdvancedToggle）：
// - count 为与默认值不同的高级字段数，显示在折叠按钮上；
// - reset() 在打开编辑框时调用：有改动过的高级字段时默认展开，否则收起；
// - reveal 作为 validateForm 的 beforeFocus 传入：出错字段在高级区时先展开，隐藏的字段才能滚动和聚焦。
// diffs 返回每个高级字段是否与默认值不同；props 为高级区内表单项的 prop（可用前缀覆盖子字段）。
export function useAdvancedFields(diffs: () => readonly unknown[], props: readonly string[] = []) {
  const open = ref(false)
  const count = computed(() => countChanged(diffs()))

  function reset() {
    open.value = count.value > 0
  }

  function reveal(errorProps: string[]) {
    if (needsReveal(errorProps, props)) {
      open.value = true
    }
  }

  return { open, count, reset, reveal }
}
