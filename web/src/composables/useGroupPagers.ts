import { computed, effectScope, onScopeDispose, watch, type Ref } from 'vue'
import { groupPageRows, groupPageUnits, type GroupItem } from '../groupSort'
import { DEFAULT_PAGE_SIZE } from '../paging'
import { usePager } from './usePager'

// 轮询会替换列表对象，分页状态按 key 保留；列表移除时同时释放其筛选和页码监听。
export function useGroupPagers<L extends { key: string }, T>(opts: {
  lists: () => L[]
  items: (list: L) => GroupItem<T>[]
  filterText: Ref<string>
  batchMode: Ref<boolean>
  isSelected: (id: string) => boolean
}) {
  const lists = computed(() => new Map(opts.lists().map((list) => [list.key, list])))
  function create(key: string) {
    const scope = effectScope(true)
    return scope.run(() => {
      const items = computed(() => {
        const list = lists.value.get(key)
        return list ? opts.items(list) : []
      })
      const units = computed(() => groupPageUnits(items.value))
      const pager = usePager(() => units.value, { resetOn: opts.filterText })
      // 选择大页后保留切回小页的入口；选择小页后按用户实际指定的条数分页。
      const paginated = computed(() => pager.total.value > Math.min(DEFAULT_PAGE_SIZE, pager.size.value))
      const rows = computed(() => paginated.value
        ? groupPageRows(pager.rows.value, opts.batchMode.value ? opts.isSelected : undefined)
        : items.value)
      return { ...pager, rows, paginated, stop: () => scope.stop() }
    })!
  }
  const pagers = new Map<string, ReturnType<typeof create>>()
  watch(lists, (current) => {
    for (const [key, pager] of pagers) {
      if (!current.has(key)) {
        pager.stop()
        pagers.delete(key)
      }
    }
  })
  onScopeDispose(() => {
    for (const pager of pagers.values()) {
      pager.stop()
    }
    pagers.clear()
  })
  return (key: string) => {
    let pager = pagers.get(key)
    if (!pager) {
      pager = create(key)
      pagers.set(key, pager)
    }
    return pager
  }
}
