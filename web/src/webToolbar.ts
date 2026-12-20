// Web 服务页工具栏与站点行的纯函数：不依赖 Vue，便于单元测试。

// offPageCount 返回已选项中不在当前显示页的数量。
// 批量选择可以跨页、跨监听累计，工具栏只显示总数时，用户容易以为只选了眼前这一页，所以单独提示。
export function offPageCount(selected: Iterable<string>, pageIds: Iterable<string>): number {
  const page = new Set(pageIds)
  let n = 0
  for (const id of selected) {
    if (!page.has(id)) {
      n++
    }
  }
  return n
}

export interface SiteStatLike {
  requests: number
  errors: number
  active: number
}

// siteStatParts 把站点统计拆成界面要显示的几段：请求数、累计错误数、进行中请求数，数量为 0 的错误与进行中不显示。
// 错误数是本次运行以来的累计值，与「当前后端不可用」（健康检查的实时结果）含义不同，界面上分开标注。
export function siteStatParts(st: SiteStatLike | null | undefined): { requests: number; errors: number; active: number } | null {
  if (!st) {
    return null
  }
  return { requests: st.requests, errors: st.errors || 0, active: st.active || 0 }
}
