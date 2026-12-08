// Webhook 与脚本「手动测试」的返回结构与辅助函数（后端见 internal/hooktest）。
// DDNS、STUN、证书、计划任务、通知中心的测试接口都返回 HookTestResult，界面统一用 HookTestButton 展示。

export interface HookVar {
  name: string
  value: string
  // 当前拿不到真实值，用示例值代替
  sample?: boolean
}

export interface WebhookTrial {
  ok: boolean
  error?: string
  method: string
  url: string
  headers: string[] | null
  body?: string
  status?: number
  response?: string
  durationMs: number
}

export interface ScriptTrial {
  ok: boolean
  error?: string
  exitCode: number
  output: string
  truncated?: boolean
  timedOut?: boolean
  durationMs: number
}

export interface HookTestResult {
  vars: HookVar[] | null
  // 模板引用了 {STUN_规则名_PORT} 等变量、但当前没有公网地址的规则名
  missingStunRules?: string[] | null
  webhook?: WebhookTrial
  script?: ScriptTrial
}

// 变量名：与后端 render 一致，取 { 与 } 之间不含花括号的内容；这里只认常见的变量名字符，
// 避免把 JSON 正文里的对象（如 {"a":1}）当成变量
const placeholderRe = /#?\{([A-Za-z_\u4e00-\u9fff][\w\-\u4e00-\u9fff]*)\}/g

// unknownPlaceholders 返回模板中引用了、但不在可用变量里的占位符（去重，保持出现顺序）。
// 这些占位符发送时会原样保留，多半是变量名拼错或大小写不对。{STUN_规则名_PORT} 等引用变量由后端单独报告，这里跳过。
export function unknownPlaceholders(templates: (string | null | undefined)[], known: string[]): string[] {
  const set = new Set(known)
  const out: string[] = []
  for (const text of templates) {
    if (!text) {
      continue
    }
    for (const m of text.matchAll(placeholderRe)) {
      const name = m[1]
      if (set.has(name) || name.startsWith('STUN_') || out.includes(name)) {
        continue
      }
      out.push(name)
    }
  }
  return out
}

// webhookTemplates 返回 Webhook 配置中会做变量替换的文本。
export function webhookTemplates(cfg: { url: string; headers?: string[] | null; body?: string; method?: string }): string[] {
  const list = [cfg.url, ...(cfg.headers ?? [])]
  if ((cfg.method ?? 'GET').toUpperCase() !== 'GET' && cfg.body) {
    list.push(cfg.body)
  }
  return list
}

// prettyBody 在内容是 JSON 时格式化缩进，便于阅读；否则原样返回。
export function prettyBody(text: string | undefined): string {
  const s = (text ?? '').trim()
  if (!s || (s[0] !== '{' && s[0] !== '[')) {
    return text ?? ''
  }
  try {
    return JSON.stringify(JSON.parse(s), null, 2)
  } catch {
    return text ?? ''
  }
}

// envNames 返回脚本中可以使用的环境变量名：原名与 GATELY_ 大写前缀两种（见 internal/script）。
export function envNames(name: string): string[] {
  return [name, 'GATELY_' + name.toUpperCase()]
}
