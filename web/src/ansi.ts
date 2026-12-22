// 第三方程序输出（容器日志等）中的 ANSI 控制序列：只认颜色与加粗这类受控样式，转换为固定的类名；
// 光标移动、清屏、标题（OSC）等其余控制序列一律丢弃。结果按文本渲染，不产生任何 HTML。纯函数，便于单元测试。

export interface AnsiSegment {
  text: string
  // 前景色类名（ansi-red 等，亮色为 ansi-bright-red），为空表示默认颜色
  fg: string
  bold: boolean
}

const COLORS = ['black', 'red', 'green', 'yellow', 'blue', 'magenta', 'cyan', 'white']

// SGR：ESC [ 参数 m；其余 CSI（ESC [ ... 字母）、OSC（ESC ] ... BEL 或 ESC \）与单字符转义直接去掉
// eslint-disable-next-line no-control-regex
const SEQ = /\x1b\[([0-9;]*)([A-Za-z])|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[@-Z\\-_]/g

// parseAnsi 把一行文本拆成带样式的片段；不含控制序列时返回单个片段
export function parseAnsi(line: string): AnsiSegment[] {
  if (!line.includes('\x1b')) {
    return [{ text: stripControl(line), fg: '', bold: false }]
  }
  const out: AnsiSegment[] = []
  let fg = ''
  let bold = false
  let last = 0
  const push = (s: string) => {
    const text = stripControl(s)
    if (!text) {
      return
    }
    const prev = out[out.length - 1]
    if (prev && prev.fg === fg && prev.bold === bold) {
      prev.text += text
    } else {
      out.push({ text, fg, bold })
    }
  }
  for (const m of line.matchAll(SEQ)) {
    push(line.slice(last, m.index))
    last = (m.index ?? 0) + m[0].length
    if (m[2] !== 'm') {
      continue
    }
    const codes = (m[1] || '0').split(';').map((x) => Number(x || 0))
    for (let i = 0; i < codes.length; i++) {
      const c = codes[i]
      if (c === 0) {
        fg = ''
        bold = false
      } else if (c === 1) {
        bold = true
      } else if (c === 22) {
        bold = false
      } else if (c >= 30 && c <= 37) {
        fg = `ansi-${COLORS[c - 30]}`
      } else if (c >= 90 && c <= 97) {
        fg = `ansi-bright-${COLORS[c - 90]}`
      } else if (c === 39) {
        fg = ''
      } else if (c === 38 || c === 48) {
        // 256 色与真彩色：跳过参数，不支持任意颜色（避免与主题冲突），回到默认颜色
        i += codes[i + 1] === 5 ? 2 : codes[i + 1] === 2 ? 4 : 0
      }
    }
  }
  push(line.slice(last))
  return out.length ? out : [{ text: '', fg: '', bold: false }]
}

// stripAnsi 去掉全部控制序列，复制与搜索时使用纯文本
export function stripAnsi(line: string): string {
  return stripControl(line.replace(SEQ, ''))
}

// stripControl 去掉除制表符以外的 C0 控制字符（退格、响铃等），避免页面显示乱码
function stripControl(s: string): string {
  // eslint-disable-next-line no-control-regex
  return s.replace(/[\x00-\x08\x0b-\x1f\x7f]/g, '')
}
