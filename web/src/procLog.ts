// 第三方程序（容器、Compose 服务）日志的数据结构，ProcessLogView 与各页面共用
export interface ProcLine {
  stream?: string
  time?: string
  text: string
  service?: string
}
export interface ProcState {
  status: string
  running: boolean
  exitCode: number
  oomKilled: boolean
  error?: string
  startedAt?: string
  finishedAt?: string
  restartCount: number
}
export interface ProcResult {
  lines: ProcLine[]
  state?: ProcState | null
  services?: string[]
}

