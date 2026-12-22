// Compose 配置编辑的纯逻辑：基础检查（可定位到行）、光标位置、保存结果的阶段判断。不依赖界面与网络。

export type LintKind = 'empty' | 'tab' | 'noServices'

export interface LintIssue {
  // 行号从 1 开始；整体问题（如缺少 services）为 0
  line: number
  kind: LintKind
}

// lintCompose 只做现有内容能确定的检查：不能为空、缩进不能用 Tab、顶层需要 services 段。
// 不解析完整 YAML，结果标为「基础检查」，不代表 docker compose 校验通过
export function lintCompose(text: string): LintIssue[] {
  if (!text.trim()) {
    return [{ line: 0, kind: 'empty' }]
  }
  const out: LintIssue[] = []
  const lines = text.split(/\r?\n/)
  let services = false
  for (let i = 0; i < lines.length; i++) {
    const l = lines[i]
    if (/^[ \t]*\t/.test(l)) {
      out.push({ line: i + 1, kind: 'tab' })
    }
    if (/^services\s*:/.test(l)) {
      services = true
    }
  }
  if (!services) {
    out.push({ line: 0, kind: 'noServices' })
  }
  return out
}

// cursorPos 把文本偏移换算成行列（均从 1 开始）
export function cursorPos(text: string, offset: number): { line: number; col: number } {
  const before = text.slice(0, Math.max(0, Math.min(offset, text.length)))
  const lines = before.split('\n')
  return { line: lines.length, col: lines[lines.length - 1].length + 1 }
}

// lineRange 返回第 line 行（从 1 开始）的起止偏移，用于定位到出错行
export function lineRange(text: string, line: number): { start: number; end: number } {
  const lines = text.split('\n')
  const n = Math.min(Math.max(1, line), lines.length)
  let start = 0
  for (let i = 0; i < n - 1; i++) {
    start += lines[i].length + 1
  }
  return { start, end: start + lines[n - 1].length }
}

// SavePhase：已保存、应用中、已保存但未应用（检查失败或应用失败）、未保存、结果未知（网络中断）
export type SavePhase = 'saved' | 'applying' | 'checkFailed' | 'applyFailed' | 'notSaved' | 'unknown'

export interface SaveOutcome {
  phase: SavePhase
  // 文件是否已写入；null 表示无法确定，需要重新读取核对
  saved: boolean | null
  task?: string
  error?: string
}

// outcomeFromResponse 解析成功响应；兼容旧后端（只有 ok 或 task 字段）
export function outcomeFromResponse(r: { ok?: boolean; task?: string; saved?: boolean; phase?: string } | null | undefined): SaveOutcome {
  if (r?.task) {
    return { phase: 'applying', saved: true, task: r.task }
  }
  return { phase: 'saved', saved: true }
}

// outcomeFromError 解析失败：带 HTTP 状态的按响应体里的 saved/phase 判断；没有状态（断网、超时）时结果未知
export function outcomeFromError(status: number, data: { saved?: boolean; phase?: string } | undefined, message: string): SaveOutcome {
  if (!status) {
    return { phase: 'unknown', saved: null, error: message }
  }
  if (data?.saved === true) {
    return { phase: 'checkFailed', saved: true, error: message }
  }
  return { phase: 'notSaved', saved: false, error: message }
}

// verifySaved 结果未知时重新读取配置核对：内容与提交的一致即已保存
export function verifySaved(sent: string, current: string | null): SaveOutcome {
  if (current === null) {
    return { phase: 'unknown', saved: null }
  }
  return current === sent ? { phase: 'saved', saved: true } : { phase: 'notSaved', saved: false }
}
