// 编辑弹窗的未保存保护：打开时记录快照，之后按深比较判断是否有修改。
// 统一接管弹窗的 Esc、遮罩点击、右上角关闭与「取消」按钮（before-close / close），
// 以及路由离开、浏览器刷新或关闭、全局搜索跳转（经 useLeaveGuard 注册）。
// 保存成功后由页面直接把 visible 设为 false，不经过确认；保存失败时弹窗与修改保持不变。
//
// 用法（各编辑弹窗只接入，不各写一套）：
//   const guard = useEditGuard({ visible: editorVisible, value: () => editing.value })
//   <el-dialog v-model="editorVisible" :before-close="guard.beforeClose">
//   <el-button @click="guard.close()">取消</el-button>
import { computed, nextTick, onScopeDispose, ref, shallowRef, watch, type Ref } from 'vue'
import { maskRevealed, snapshot } from '../editGuard'
import { SECRET_MASK } from '../secrets'
import { askDiscard, useLeaveGuard, type DiscardText } from './useLeaveGuard'

// revealed 为编辑弹窗打开期间通过「显示」取回的密钥明文：比较时换回占位符，查看密钥不算修改。
// 所有编辑弹窗都关闭后清空，不长期保留明文。
const revealed = shallowRef(new Set<string>())
let openGuards = 0

// noteRevealedSecret 由 SecretInput 在取回明文后调用
export function noteRevealedSecret(value: string) {
  if (!value || openGuards === 0) {
    return
  }
  const next = new Set(revealed.value)
  next.add(value)
  revealed.value = next
}

function guardOpened() {
  openGuards++
}

function guardClosed() {
  openGuards = Math.max(0, openGuards - 1)
  if (openGuards === 0 && revealed.value.size) {
    revealed.value = new Set()
  }
}

// CLOSE_TEXT 为关闭编辑弹窗时的确认文案
const CLOSE_TEXT: DiscardText = { message: 'editGuard.closeConfirm', confirm: 'editGuard.discard' }

export interface EditGuardOptions {
  // visible 为弹窗的显示状态
  visible: Ref<boolean>
  // value 返回需要保护的编辑内容（可组合多个字段，如站点内容与所属监听）
  value: () => unknown
  // disabled 返回 true 时不保护（如只读查看），关闭不询问
  disabled?: () => boolean
  // leaveGuard 为 false 时只接管弹窗自身的关闭，不注册路由离开等页面级保护（用于非页面组件里的测试）
  leaveGuard?: boolean
  // confirm 可选：替换关闭弹窗时的放弃确认（如写明文件名、默认聚焦「继续编辑」），返回 true 表示放弃修改；不传时沿用通用确认
  confirm?: () => Promise<boolean>
}

export function useEditGuard(opts: EditGuardOptions) {
  // base 为打开时的快照，null 表示弹窗未打开或快照尚未生成
  const base = ref<string | null>(null)
  // generation 区分每次打开：快速关闭再打开时，上一次排队的快照不覆盖本次
  let generation = 0

  // capture 记录当前内容为快照：打开后等表单组件挂载并完成初始规范化（如数字框补默认值）再记录
  async function capture() {
    const gen = ++generation
    base.value = null
    await nextTick()
    await nextTick()
    if (gen === generation && opts.visible.value) {
      base.value = current()
    }
  }

  // current 返回当前内容的快照，已揭示的密钥按占位符计
  function current(): string {
    return snapshot(opts.value(), maskRevealed(revealed.value, SECRET_MASK))
  }

  // counted 表示本弹窗已计入打开数，避免重复计数
  let counted = false
  watch(
    opts.visible,
    (v) => {
      if (v) {
        if (!counted) {
          counted = true
          guardOpened()
        }
        void capture()
      } else {
        generation++
        base.value = null
        if (counted) {
          counted = false
          guardClosed()
        }
      }
    },
    // 同步触发：同一轮里先关闭再打开（如保存后接着打开下一项）也能重新生成快照
    { immediate: true, flush: 'sync' },
  )
  onScopeDispose(() => {
    if (counted) {
      counted = false
      guardClosed()
    }
  })

  const dirty = computed(() => {
    if (!opts.visible.value || (opts.disabled && opts.disabled())) {
      return false
    }
    return base.value !== null && current() !== base.value
  })

  // confirmClose 有修改时询问是否放弃，返回 true 表示可以关闭
  async function confirmClose(): Promise<boolean> {
    if (!dirty.value) {
      return true
    }
    return opts.confirm ? opts.confirm() : askDiscard(CLOSE_TEXT)
  }

  // beforeClose 交给 el-dialog / el-drawer 的 before-close：Esc、遮罩与关闭按钮都经过这里
  async function beforeClose(done: (cancel?: boolean) => void) {
    if (await confirmClose()) {
      done()
    }
  }

  // close 供「取消」按钮调用，返回是否已关闭
  async function close(): Promise<boolean> {
    if (!(await confirmClose())) {
      return false
    }
    opts.visible.value = false
    return true
  }

  // rebase 以当前内容为新的快照（如部分内容已单独保存，但弹窗继续编辑）
  function rebase() {
    if (opts.visible.value) {
      base.value = current()
    }
  }

  if (opts.leaveGuard !== false) {
    useLeaveGuard(() => dirty.value)
  }

  return { dirty, beforeClose, close, rebase, confirmClose }
}
