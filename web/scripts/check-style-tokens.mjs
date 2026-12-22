// 样式令牌棘轮：统计每个 .vue 的 <style> 中写死的字号、间距、圆角像素值，只允许减少、不允许增加。
// 基线在 scripts/style-tokens.baseline.json（文件相对路径 → 次数），不在基线里的文件（新组件）必须为 0。
// 用法：
//   node scripts/check-style-tokens.mjs            校验，超出基线时列出位置并以非零退出
//   node scripts/check-style-tokens.mjs --update   按当前源码重写基线（只会让数字变小时才应提交）
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

// 受约束的属性：字号、间距（gap/padding/margin）、圆角。0、1px（细线微调）与 calc/var 内的值不计入
const PROP_RE = /^\s*(font-size|gap|row-gap|column-gap|padding(?:-[a-z]+)?|margin(?:-[a-z]+)?|border-radius)\s*:\s*([^;}]+)/
const PX_RE = /(^|[\s(,])(\d+(?:\.\d+)?)px/g

// countLine 返回一行声明里需要换成令牌的像素值个数
export function countLine(line) {
  const m = PROP_RE.exec(line)
  if (!m) {
    return 0
  }
  const value = m[2]
  // calc()/var()/max()/min() 里的像素多是布局计算，不在令牌约束范围内
  if (/\b(calc|var|max|min|clamp)\(/.test(value)) {
    return 0
  }
  let n = 0
  for (const px of value.matchAll(PX_RE)) {
    const v = Number(px[2])
    if (v > 1) {
      n++
    }
  }
  return n
}

// styleBlocks 取出 .vue 文件中全部 <style> 块的文本及其起始行号
export function styleBlocks(text) {
  const out = []
  const re = /<style\b[^>]*>([\s\S]*?)<\/style>/g
  for (const m of text.matchAll(re)) {
    const startLine = text.slice(0, m.index).split('\n').length
    out.push({ css: m[1], startLine })
  }
  return out
}

// scanFile 返回文件内每处写死像素值的行号与内容
export function scanFile(text) {
  const hits = []
  for (const block of styleBlocks(text)) {
    block.css.split('\n').forEach((line, i) => {
      const n = countLine(line)
      if (n > 0) {
        hits.push({ line: block.startLine + i, text: line.trim(), n })
      }
    })
  }
  return hits
}

function walk(dir, out = []) {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name)
    if (e.isDirectory()) {
      walk(p, out)
    } else if (e.name.endsWith('.vue')) {
      out.push(p)
    }
  }
  return out
}

// scanTree 统计 web 目录下 src 中所有 .vue 的次数（键为相对 web 目录的路径）
export function scanTree(webDir) {
  const counts = {}
  const hits = {}
  for (const f of walk(join(webDir, 'src')).sort()) {
    const rel = relative(webDir, f).split('\\').join('/')
    const h = scanFile(readFileSync(f, 'utf8'))
    const n = h.reduce((s, x) => s + x.n, 0)
    if (n > 0) {
      counts[rel] = n
      hits[rel] = h
    }
  }
  return { counts, hits }
}

// compare 返回超出基线的文件：新文件基线视为 0
export function compare(counts, baseline) {
  const over = []
  for (const [file, n] of Object.entries(counts)) {
    const allowed = baseline[file] ?? 0
    if (n > allowed) {
      over.push({ file, n, allowed })
    }
  }
  return over
}

const webDir = resolve(fileURLToPath(import.meta.url), '../..')
const baselinePath = join(webDir, 'scripts/style-tokens.baseline.json')

export function loadBaseline() {
  return JSON.parse(readFileSync(baselinePath, 'utf8'))
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const { counts, hits } = scanTree(webDir)
  if (process.argv.includes('--update')) {
    writeFileSync(baselinePath, JSON.stringify(counts, null, 2) + '\n')
    const total = Object.values(counts).reduce((s, n) => s + n, 0)
    console.log(`baseline updated: ${Object.keys(counts).length} files, ${total} hard-coded values`)
    process.exit(0)
  }
  const over = compare(counts, loadBaseline())
  if (over.length === 0) {
    console.log('style tokens: ok')
    process.exit(0)
  }
  for (const o of over) {
    console.error(`${o.file}: ${o.n} hard-coded values (baseline ${o.allowed}), use --g-* tokens from src/style.css`)
    for (const h of hits[o.file]) {
      console.error(`  ${o.file}:${h.line}  ${h.text}`)
    }
  }
  process.exit(1)
}
