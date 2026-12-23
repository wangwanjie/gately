// 容器终端（docker exec）连接的状态机与实例代次：保证同一时刻只有一条有效连接，旧套接字的迟到回调不会改动新连接的状态。
// 纯函数，不依赖界面与网络。

// ExecStatus：
// idle 尚未连接；connecting 连接中；connected 已连接；closed 连接意外断开；failed 连接失败（如缺少 Shell）；
// userClosed 用户主动断开（切回时显示「新建终端」）；frozen 容器已停止或已更换，输入冻结
export type ExecStatus = 'idle' | 'connecting' | 'connected' | 'closed' | 'failed' | 'userClosed' | 'frozen'

// fail：连上后很快被服务端关闭并带有错误说明（如容器里没有所选 Shell），按连接失败处理
// thaw：容器重新运行（如在详情里重启后），冻结解除为已断开，可手动重新连接
export type ExecEvent = 'connect' | 'open' | 'error' | 'close' | 'fail' | 'userClose' | 'freeze' | 'thaw'

// nextStatus 返回事件发生后的状态；不适用的事件保持原状态
export function nextStatus(cur: ExecStatus, ev: ExecEvent): ExecStatus {
  switch (ev) {
    case 'connect':
      // 连接中或已连接时再次连接无效：防止连点产生第二条 exec；冻结后不再自动连接
      return cur === 'connecting' || cur === 'connected' || cur === 'frozen' ? cur : 'connecting'
    case 'open':
      return cur === 'connecting' ? 'connected' : cur
    case 'error':
      return cur === 'connecting' ? 'failed' : cur
    case 'close':
      if (cur === 'connecting') {
        return 'failed'
      }
      return cur === 'connected' ? 'closed' : cur
    case 'fail':
      return cur === 'connecting' || cur === 'connected' ? 'failed' : cur
    case 'userClose':
      return cur === 'connecting' || cur === 'connected' ? 'userClosed' : cur
    case 'freeze':
      return cur === 'idle' || cur === 'userClosed' ? cur : 'frozen'
    case 'thaw':
      return cur === 'frozen' ? 'closed' : cur
  }
}

// isLive 为连接中或已连接：关闭抽屉、离开页面前需要提示会断开
export function isLive(s: ExecStatus): boolean {
  return s === 'connecting' || s === 'connected'
}

// canConnect 判断当前能否发起新连接
export function canConnect(s: ExecStatus): boolean {
  return s !== 'connecting' && nextStatus(s, 'connect') === 'connecting'
}

// createGeneration 返回实例代次计数器：每次发起连接取一个新代次，回调先核对代次再处理
export function createGeneration() {
  let gen = 0
  return {
    next(): number {
      gen++
      return gen
    },
    isCurrent(g: number): boolean {
      return g === gen
    },
    // current 返回当前代次：异步操作（如读剪贴板）开始前记下，结束后用 isCurrent 核对目标是否已更换
    current(): number {
      return gen
    },
    // invalidate 让所有已发出的代次失效（卸载、换容器时调用）
    invalidate() {
      gen++
    },
  }
}

// freezeReason 根据容器当前状态给出冻结原因：容器已消失（多为被重建）或已不在运行；无需冻结时返回空字符串
export function freezeReason(c: { state: string } | undefined, gone: boolean): '' | 'gone' | 'stopped' {
  if (gone || !c) {
    return 'gone'
  }
  return c.state === 'running' ? '' : 'stopped'
}

// QUICK_FAIL_MS：连接打开后这么短时间内就被关闭，视为启动失败（Shell 不存在、用户无效等），保留错误摘要供手动重试
export const QUICK_FAIL_MS = 2000

// closedAsFailure 判断一次关闭是否算作连接失败：收到过服务端错误说明，或打开后很快就关闭
export function closedAsFailure(openedAt: number, closedAt: number, notice: boolean): boolean {
  return notice || (openedAt > 0 && closedAt - openedAt < QUICK_FAIL_MS)
}

// errorSummary 从终端输出里取错误摘要：去掉控制序列，保留最后一段非空文本，最长 300 字符
export function errorSummary(text: string): string {
  const clean = text.replace(/\x1b\[[0-9;?]*[A-Za-z]/g, '').replace(/[\x00-\x08\x0b-\x1f]/g, '')
  const lines = clean.split(/\r?\n/).map((l) => l.trim()).filter(Boolean)
  return (lines.slice(-2).join(' ') || '').slice(-300)
}
