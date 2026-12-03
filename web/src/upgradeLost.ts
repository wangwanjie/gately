// 在线升级进度丢失的判定。服务重启后升级状态保存在内存里，新进程返回空状态；
// 浏览器若错过了 restarting，就要靠运行版本确认升级是否已经完成。

export type LostAction = 'wait' | 'done' | 'lost'

// 连续收到空状态的次数上限，超过后提示用户自行确认
export const MAX_EMPTY_POLLS = 5

// sameVersion 忽略 v 前缀与大小写比较两个版本号
export function sameVersion(a: string, b: string): boolean {
  const n = (s: string) => s.trim().replace(/^v/i, '').toLowerCase()
  return n(a) !== '' && n(a) === n(b)
}

// lostAction 根据当前运行版本与连续空状态次数决定下一步：
// done 表示服务已运行目标版本，lost 表示无法确认目标版本，wait 表示继续轮询。
export function lostAction(running: string, target: string, empties: number): LostAction {
  if (target && sameVersion(running, target)) {
    return 'done'
  }
  if (empties >= MAX_EMPTY_POLLS) {
    return 'lost'
  }
  return 'wait'
}
