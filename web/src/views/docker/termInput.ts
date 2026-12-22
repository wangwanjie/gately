// 容器终端输入辅助：Ctrl/Alt 修饰键只作用于下一次输入的一个字符。纯函数。
import { ctrlChar } from '../../components/terminal/terminalKeys'

export interface Mods {
  ctrl: boolean
  alt: boolean
}

// applyMods 把修饰键套到一次输入上：单个字符按 Ctrl/Alt 转换；粘贴等多字符输入原样发送。
// reset 为 true 表示修饰键已用掉（或被多字符输入作废），调用方应立即复位
export function applyMods(d: string, mods: Mods): { out: string; reset: boolean } {
  if (!mods.ctrl && !mods.alt) {
    return { out: d, reset: false }
  }
  if (d.length !== 1) {
    return { out: d, reset: true }
  }
  let out = mods.ctrl ? ctrlChar(d) : d
  if (mods.alt) {
    out = '\x1b' + out
  }
  return { out, reset: true }
}

// lineCount 统计粘贴文本的行数（末尾单个换行只是执行这一条命令，不算多一行）
export function pasteLines(text: string): number {
  const body = text.replace(/\r?\n$/, '')
  return body ? body.split(/\r\n|\r|\n/).length : 0
}
