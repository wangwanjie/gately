// 编辑表单「高级设置」折叠区的纯函数（供 useAdvancedFields 与单元测试使用）。

// countChanged 统计与默认值不同的高级字段数（传入每个字段「是否已改动」的布尔值）
export function countChanged(diffs: readonly unknown[]): number {
  let n = 0
  for (const d of diffs) {
    if (d) {
      n++
    }
  }
  return n
}

// propMatches 判断校验出错的字段 prop 是否属于某个高级字段：
// 完全相同，或是它的子字段（如高级字段 'records' 覆盖 'records.0.domain'、'records[0]'）
export function propMatches(errorProp: string, advProp: string): boolean {
  if (!errorProp || !advProp) {
    return false
  }
  if (errorProp === advProp) {
    return true
  }
  return errorProp.startsWith(advProp + '.') || errorProp.startsWith(advProp + '[')
}

// needsReveal 判断校验出错的字段中是否有位于高级区的，有则需要先展开高级区再滚动聚焦
export function needsReveal(errorProps: readonly string[], advProps: readonly string[]): boolean {
  for (const e of errorProps) {
    for (const a of advProps) {
      if (propMatches(e, a)) {
        return true
      }
    }
  }
  return false
}
