// Android 输入法连续按键去重。
//
// Android Chrome 上 Gboard 等输入法的每次按键都以 keyCode=229 的 keydown 加 insertText 的 input 事件提交，
// xterm 在 keydown 时记下 textarea 旧值，并在 setTimeout(0) 里用新值减旧值得到输入。
// 若两次按键落在同一个任务周期内（快速连按、蓝牙键盘连发、输入法批量提交），第一次的旧值已经过期，
// 会把前一个字符再发一遍（实测 "ab" 被发成 "ab" + "b"）。
// 这里在 Android 上接管这类 input：直接经 term.input 发出 data（与 onData 同一路径，修饰键照常生效），
// 并把 textarea 恢复为按键前的值，使 xterm 随后的差值计算新旧相同、什么都不发，从而既不丢字也不重复。
// 不能直接清空：旧值非空时 xterm 会把变短当成退格。组词（拼音等）不受影响。

export interface ImeInputLike {
  inputType: string
  data: string | null
  isComposing?: boolean
  defaultPrevented?: boolean
}

export interface ImeState {
  // 最近一次 keydown 的 keyCode
  lastKeyCode: number
  // 是否处于 compositionstart 与 compositionend 之间
  composing: boolean
  // 最近一次 keydown 时 textarea 的值，与 xterm 记下的旧值一致
  valueAtKeyDown: string
}

// isAndroid 判断当前浏览器是否运行在 Android 上
export function isAndroid(ua: string): boolean {
  return /Android/i.test(ua)
}

// shouldTakeOver 判断一次 input 事件是否需要接管：
// 只处理非组词状态下、紧随 keyCode=229 的 insertText，且 xterm 自己没有处理（未 preventDefault）
export function shouldTakeOver(ev: ImeInputLike, state: ImeState): boolean {
  if (state.composing || ev.isComposing) {
    return false
  }
  if (ev.defaultPrevented) {
    return false
  }
  if (state.lastKeyCode !== 229) {
    return false
  }
  return ev.inputType === 'insertText' && !!ev.data
}

// 捕获阶段监听；用对象形式，确保移除时与添加时匹配
const CAPTURE: AddEventListenerOptions = { capture: true }

interface TermLike {
  textarea?: HTMLTextAreaElement
  input(data: string, wasUserInput?: boolean): void
}

// attachAndroidImeFix 在 Android 上为 xterm 的 textarea 挂上去重处理，返回解除函数；其他平台不做任何事
export function attachAndroidImeFix(term: TermLike, ua: string = navigator.userAgent): () => void {
  const ta = term.textarea
  if (!ta || !isAndroid(ua)) {
    return () => undefined
  }
  const state: ImeState = { lastKeyCode: 0, composing: false, valueAtKeyDown: '' }
  const onKeyDown = (e: KeyboardEvent) => {
    state.lastKeyCode = e.keyCode
    state.valueAtKeyDown = ta.value
  }
  const onStart = () => {
    state.composing = true
  }
  const onEnd = () => {
    state.composing = false
  }
  const onInput = (e: Event) => {
    const ie = e as InputEvent
    if (!shouldTakeOver(ie, state)) {
      return
    }
    // xterm 在同一目标上先注册了捕获监听，此时它已决定不处理；由这里发出，并恢复按键前的值让它稍后的差值为空
    term.input(ie.data as string, true)
    ta.value = state.valueAtKeyDown
    state.lastKeyCode = 0
  }
  ta.addEventListener('keydown', onKeyDown, CAPTURE)
  ta.addEventListener('compositionstart', onStart, CAPTURE)
  ta.addEventListener('compositionend', onEnd, CAPTURE)
  ta.addEventListener('input', onInput, CAPTURE)
  return () => {
    ta.removeEventListener('keydown', onKeyDown, CAPTURE)
    ta.removeEventListener('compositionstart', onStart, CAPTURE)
    ta.removeEventListener('compositionend', onEnd, CAPTURE)
    ta.removeEventListener('input', onInput, CAPTURE)
  }
}
