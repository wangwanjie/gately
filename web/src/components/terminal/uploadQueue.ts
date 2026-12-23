// SFTP 上传队列：建批时固定连接、目标目录与文件列表，之后切换主机、收起面板都不改变请求去向。
// 队列放在终端页内存里（不持久化文件或内容），按加入顺序逐个上传，每个文件单独显示进度、失败原因与重试。
// 与 Vue 无关：wrap 传入 reactive 后状态变为响应式，单测里直接用普通对象。

export type UpStatus = 'wait' | 'run' | 'done' | 'error' | 'stopped'

export interface UpItem {
  id: number
  // name 为相对路径（上传文件夹时含子目录）
  name: string
  size: number
  status: UpStatus
  percent: number
  // msg 为失败或中止的原因
  msg: string
}

export interface UpBatch {
  id: number
  // connKey、connName、dir 在建批时固定
  connKey: string
  connName: string
  dir: string
  items: UpItem[]
}

// UpFile 为待上传的文件与相对路径
export interface UpFile {
  file: Blob & { name: string }
  rel: string
}

// UploadFn 执行单个文件的上传：signal 中止时应尽快结束并抛出错误
export type UploadFn = (req: { connKey: string; dir: string; file: UpFile }, onProgress: (percent: number) => void, signal: AbortSignal) => Promise<void>

export interface QueueOptions {
  upload: UploadFn
  // wrap 把状态对象变成响应式（页面里传 reactive）
  wrap?: <T extends object>(o: T) => T
  // onItemDone 在每个文件结束（成功、失败或中止）后调用，用于刷新正在查看的目录
  onItemDone?: (batch: UpBatch, item: UpItem) => void
  // abortedMsg 返回中止时记录的说明（提示远端可能留下不完整的文件）
  abortedMsg?: () => string
  stoppedMsg?: () => string
}

export interface BatchSummary {
  total: number
  done: number
  failed: number
  running: number
  waiting: number
  // finished 为没有等待或进行中的文件
  finished: boolean
}

// summarize 统计一批的进度
export function summarize(b: Pick<UpBatch, 'items'>): BatchSummary {
  const s = { total: b.items.length, done: 0, failed: 0, running: 0, waiting: 0, finished: false }
  for (const it of b.items) {
    if (it.status === 'done') {
      s.done++
    } else if (it.status === 'error' || it.status === 'stopped') {
      s.failed++
    } else if (it.status === 'run') {
      s.running++
    } else {
      s.waiting++
    }
  }
  s.finished = s.running === 0 && s.waiting === 0
  return s
}

// retryIds 返回一批中可重试的文件（失败或中止的），成功的不再上传
export function retryIds(b: Pick<UpBatch, 'items'>): number[] {
  return b.items.filter((it) => it.status === 'error' || it.status === 'stopped').map((it) => it.id)
}

export function createUploadQueue(opts: QueueOptions) {
  const wrap = opts.wrap ?? (<T extends object>(o: T) => o)
  const state = wrap({ batches: [] as UpBatch[] })
  // files 保存 File 对象（不进响应式），文件成功或清除后释放
  const files = new Map<number, UpFile>()
  let seq = 0
  let pumping = false
  let current: { itemId: number; ctrl: AbortController } | null = null

  // add 新建一批：连接、目录与文件列表在此固定
  function add(connKey: string, connName: string, dir: string, list: UpFile[]): UpBatch | null {
    if (!list.length || !connKey) {
      return null
    }
    const batch: UpBatch = { id: ++seq, connKey, connName, dir, items: [] }
    for (const f of list) {
      const id = ++seq
      files.set(id, f)
      batch.items.push({ id, name: f.rel, size: f.file.size, status: 'wait', percent: 0, msg: '' })
    }
    state.batches.push(batch)
    void pump()
    // 返回响应式代理里的那一批，调用方后续读取到的状态与界面一致
    return state.batches[state.batches.length - 1]
  }

  function nextWaiting(): { batch: UpBatch; item: UpItem } | null {
    for (const batch of state.batches) {
      for (const item of batch.items) {
        if (item.status === 'wait') {
          return { batch, item }
        }
      }
    }
    return null
  }

  // pump 按加入顺序逐个上传；已在运行时不重复启动
  async function pump() {
    if (pumping) {
      return
    }
    pumping = true
    try {
      for (;;) {
        const next = nextWaiting()
        if (!next) {
          break
        }
        const { batch, item } = next
        const file = files.get(item.id)
        if (!file) {
          item.status = 'error'
          item.msg = opts.stoppedMsg?.() ?? 'missing file'
          continue
        }
        const ctrl = new AbortController()
        current = { itemId: item.id, ctrl }
        item.status = 'run'
        item.percent = 0
        item.msg = ''
        try {
          await opts.upload({ connKey: batch.connKey, dir: batch.dir, file }, (p) => {
            item.percent = p
          }, ctrl.signal)
          if (ctrl.signal.aborted) {
            throw new Error('aborted')
          }
          item.status = 'done'
          item.percent = 100
          files.delete(item.id)
        } catch (e) {
          if (ctrl.signal.aborted) {
            item.status = 'stopped'
            item.msg = opts.abortedMsg?.() ?? 'aborted'
          } else {
            item.status = 'error'
            item.msg = (e as Error)?.message ?? String(e)
          }
        } finally {
          current = null
        }
        opts.onItemDone?.(batch, item)
      }
    } finally {
      pumping = false
    }
  }

  function findBatch(id: number): UpBatch | undefined {
    return state.batches.find((b) => b.id === id)
  }

  // stopWaiting 停止一批（不传则全部）中还在等待的文件；正在上传的不受影响
  function stopWaiting(batchId?: number) {
    for (const b of state.batches) {
      if (batchId !== undefined && b.id !== batchId) {
        continue
      }
      for (const it of b.items) {
        if (it.status === 'wait') {
          it.status = 'stopped'
          it.msg = opts.stoppedMsg?.() ?? 'stopped'
        }
      }
    }
  }

  // abortCurrent 中止正在上传的文件（属于 batchId 时；不传则不论批次）
  function abortCurrent(batchId?: number) {
    if (!current) {
      return
    }
    if (batchId !== undefined) {
      const b = findBatch(batchId)
      if (!b || !b.items.some((it) => it.id === current?.itemId)) {
        return
      }
    }
    current.ctrl.abort()
  }

  // abortAll 停止全部等待项并中止当前上传（离开页面时）
  function abortAll() {
    stopWaiting()
    abortCurrent()
  }

  // retry 重新排队失败或中止的文件：传 itemId 只重试这一个，否则重试整批的失败项
  function retry(batchId: number, itemId?: number) {
    const b = findBatch(batchId)
    if (!b) {
      return
    }
    const ids = itemId !== undefined ? [itemId] : retryIds(b)
    for (const it of b.items) {
      if (ids.includes(it.id) && (it.status === 'error' || it.status === 'stopped') && files.has(it.id)) {
        it.status = 'wait'
        it.percent = 0
        it.msg = ''
      }
    }
    void pump()
  }

  // clearFinished 移除已全部结束的批次并释放文件
  function clearFinished() {
    const keep: UpBatch[] = []
    for (const b of state.batches) {
      if (summarize(b).finished) {
        for (const it of b.items) {
          files.delete(it.id)
        }
      } else {
        keep.push(b)
      }
    }
    state.batches.splice(0, state.batches.length, ...keep)
  }

  // active 为有等待或进行中的文件
  function active(): boolean {
    return state.batches.some((b) => !summarize(b).finished)
  }

  return { state, add, stopWaiting, abortCurrent, abortAll, retry, clearFinished, active, pump }
}

export type UploadQueue = ReturnType<typeof createUploadQueue>

// shellQuote 把路径转成可安全填入 Shell 的文本：只含常见安全字符时原样返回，否则用单引号包起来；
// 含换行、回车或其他控制字符时返回 null（只允许复制，不填入终端，避免被当作回车执行）
export function shellQuote(p: string): string | null {
  if (!p || /[\u0000-\u001f\u007f]/.test(p)) {
    return null
  }
  if (/^[A-Za-z0-9_/.,:@%+=-]+$/.test(p)) {
    return p
  }
  return "'" + p.replace(/'/g, "'\\''") + "'"
}

// uploadFormData 组装单个文件的上传表单。后端按 multipart 顺序流式读取：path 与 relativePaths
// 必须写在 files 之前，否则处理文件时还没读到相对路径，上传文件夹时子目录会丢失、同名文件互相覆盖。
export function uploadFormData(dir: string, file: UpFile): FormData {
  const fd = new FormData()
  fd.append('path', dir)
  if (file.rel !== file.file.name) {
    fd.append('relativePaths', file.rel)
  }
  fd.append('files', file.file, file.file.name)
  return fd
}
