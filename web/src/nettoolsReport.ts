// 网络诊断报告的纯文本：标题、状态、起止时间（含时区）、耗时、错误、逐行输出与局域网扫描结果。纯函数，便于单元测试。
import { fullTime } from './logRows.ts'

export interface ReportTask {
  title: string
  status: string
  error?: string
  lines: string[]
  started: string
  finished?: string
  tool: string
  result?: unknown
}

export interface ReportLabels {
  heading: string
  task: string
  status: string
  statusText: string
  started: string
  finished: string
  duration: string
  error: string
  output: string
  hosts: string
  hostColumns: string
}

interface Host {
  ip: string
  mac?: string
  hostname?: string
  ports?: number[]
}

// nettoolsReport 生成可直接粘贴到工单或聊天里的诊断报告
export function nettoolsReport(t: ReportTask, l: ReportLabels): string {
  const out = [l.heading, `${l.task}: ${t.title}`, `${l.status}: ${l.statusText}`, `${l.started}: ${fullTime(t.started)}`]
  if (t.finished) {
    out.push(`${l.finished}: ${fullTime(t.finished)}`)
    const ms = Date.parse(t.finished) - Date.parse(t.started)
    if (Number.isFinite(ms) && ms >= 0) {
      out.push(`${l.duration}: ${(ms / 1000).toFixed(1)} s`)
    }
  }
  if (t.error) {
    out.push(`${l.error}: ${t.error}`)
  }
  out.push('', `--- ${l.output} ---`, ...t.lines)
  if (t.tool === 'scan' && Array.isArray(t.result) && t.result.length) {
    out.push('', `--- ${l.hosts} ---`, l.hostColumns)
    for (const h of t.result as Host[]) {
      out.push([h.ip, h.mac || '-', h.hostname || '-', (h.ports ?? []).join(',') || '-'].join('\t'))
    }
  }
  return out.join('\n')
}
