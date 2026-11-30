// 把 website/.vitepress/theme/sponsors.json 的致谢名单写进 10 份 README 的赞助小节。
// 用法：node tools/sponsors/sync.mjs（在仓库根目录运行）；改完名单后运行一次，再提交。
// README 中 <!-- sponsors:start --> 与 <!-- sponsors:end --> 之间的内容由本脚本生成，不要手改。
import { readFileSync, writeFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('website/.vitepress/theme/sponsors.json', 'utf8'))
const sponsors = data.sponsors ?? []

// 每种语言的「致谢」引导语；名单为空时只放引导语
const files = {
  'README.md': 'Thanks to our sponsors:',
  'README.zh-CN.md': '感谢以下赞助者：',
  'docs/readme/README.zh-TW.md': '感謝以下贊助者：',
  'docs/readme/README.ja.md': '支援してくださった皆さんに感謝します：',
  'docs/readme/README.ko.md': '후원해 주신 분들께 감사드립니다:',
  'docs/readme/README.es.md': 'Gracias a nuestros patrocinadores:',
  'docs/readme/README.fr.md': 'Merci à nos soutiens :',
  'docs/readme/README.de.md': 'Danke an unsere Unterstützer:',
  'docs/readme/README.ru.md': 'Спасибо тем, кто нас поддерживает:',
  'docs/readme/README.pt-BR.md': 'Obrigado aos nossos apoiadores:',
}

// 昵称里的 Markdown 特殊字符转义，避免被渲染成链接或格式
function esc(s) {
  return String(s).replace(/([\\`*_[\]<>|])/g, '\\$1')
}

const list = sponsors.map((p) => (p.url ? `[${esc(p.name)}](${p.url})` : esc(p.name))).join(' · ')

let changed = 0
for (const [file, lead] of Object.entries(files)) {
  const src = readFileSync(file, 'utf8')
  const re = /<!-- sponsors:start -->[\s\S]*?<!-- sponsors:end -->/
  if (!re.test(src)) {
    console.error(`${file}: 缺少 sponsors 标记`)
    process.exitCode = 1
    continue
  }
  const body = list ? `\n${lead} ${list}\n` : '\n'
  const out = src.replace(re, `<!-- sponsors:start -->${body}<!-- sponsors:end -->`)
  if (out !== src) {
    writeFileSync(file, out)
    changed++
  }
}
console.log(`名单 ${sponsors.length} 人，更新 ${changed} 份 README`)
