// SFTP 上传队列与路径填入（C3）：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { createUploadQueue, retryIds, shellQuote, summarize, uploadFormData } from '../src/components/terminal/uploadQueue.ts'

function read(rel) {
  return readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
}

const file = (name, size = 10) => ({ file: { name, size }, rel: name })
const tick = () => new Promise((r) => setTimeout(r, 0))

// fakeUpload 记录每次请求，按调用方的指令成功、失败或等待中止
function fakeUpload() {
  const calls = []
  const upload = (req, onProgress, signal) =>
    new Promise((resolve, reject) => {
      const c = { req, resolve, reject, onProgress, signal }
      calls.push(c)
      signal.addEventListener('abort', () => reject(new Error('aborted')), { once: true })
    })
  return { calls, upload }
}

test('批次固定主机与目录：之后加入其他主机的批次不影响先前批次的请求去向，逐个顺序上传', async () => {
  const f = fakeUpload()
  const q = createUploadQueue({ upload: f.upload })
  q.add('gw-02', '网关-02', '/srv/a', [file('1'), file('2'), file('3')])
  // 用户随后切到另一台主机、另一个目录又传了一批
  q.add('gw-05', '网关-05', '/tmp', [file('x')])
  await tick()
  assert.equal(f.calls.length, 1, '同时只上传一个文件')
  for (let i = 0; i < 3; i++) {
    assert.deepEqual([f.calls[i].req.connKey, f.calls[i].req.dir, f.calls[i].req.file.rel], ['gw-02', '/srv/a', String(i + 1)])
    f.calls[i].onProgress(50)
    f.calls[i].resolve()
    await tick()
  }
  assert.deepEqual([f.calls[3].req.connKey, f.calls[3].req.dir], ['gw-05', '/tmp'])
  f.calls[3].resolve()
  await tick()
  assert.deepEqual(q.state.batches.map((b) => summarize(b).done), [3, 1])
  assert.equal(q.active(), false)
})

test('失败记录原因，只重试失败的文件；单个文件也可单独重试', async () => {
  const f = fakeUpload()
  const q = createUploadQueue({ upload: f.upload })
  const b = q.add('k', 'K', '/d', [file('ok'), file('bad1'), file('bad2')])
  await tick()
  f.calls[0].resolve(); await tick()
  f.calls[1].reject(new Error('磁盘已满')); await tick()
  f.calls[2].reject(new Error('权限不足')); await tick()
  assert.deepEqual(b.items.map((it) => [it.status, it.msg]), [['done', ''], ['error', '磁盘已满'], ['error', '权限不足']])
  assert.equal(retryIds(b).length, 2)
  q.retry(b.id, b.items[2].id)
  await tick()
  assert.equal(f.calls.length, 4)
  assert.equal(f.calls[3].req.file.rel, 'bad2', '单独重试只上传这一个')
  f.calls[3].resolve(); await tick()
  q.retry(b.id)
  await tick()
  assert.equal(f.calls.length, 5)
  assert.equal(f.calls[4].req.file.rel, 'bad1', '整批重试只处理剩下的失败项，成功的不重传')
  f.calls[4].resolve(); await tick()
  assert.equal(summarize(b).done, 3)
})

test('停止等待项与中止当前：中止的文件说明可能留下部分内容，可再重试', async () => {
  const f = fakeUpload()
  const q = createUploadQueue({ upload: f.upload, abortedMsg: () => 'partial', stoppedMsg: () => 'stopped' })
  const b = q.add('k', 'K', '/d', [file('a'), file('b'), file('c')])
  await tick()
  q.stopWaiting(b.id)
  assert.deepEqual(b.items.map((it) => it.status), ['run', 'stopped', 'stopped'])
  q.abortCurrent(b.id)
  await tick()
  assert.deepEqual([b.items[0].status, b.items[0].msg], ['stopped', 'partial'])
  assert.equal(q.active(), false)
  assert.equal(f.calls.length, 1, '停止后不再发起请求')
  // 中止其他批次的文件不影响本批
  const b2 = q.add('k2', 'K2', '/e', [file('z')])
  await tick()
  q.abortCurrent(b.id)
  assert.equal(b2.items[0].status, 'run')
  f.calls[1].resolve(); await tick()
  q.retry(b.id)
  await tick()
  assert.equal(f.calls[2].req.file.rel, 'a')
})

test('上传期间重复触发 pump 不会并发；清除只移除已结束的批次；离开时全部中止', async () => {
  const f = fakeUpload()
  const q = createUploadQueue({ upload: f.upload })
  q.add('k', 'K', '/d', [file('a'), file('b')])
  await tick()
  void q.pump()
  void q.pump()
  await tick()
  assert.equal(f.calls.length, 1)
  f.calls[0].resolve(); await tick()
  const done = q.add('k', 'K', '/d', [])
  assert.equal(done, null, '空列表不建批')
  q.clearFinished()
  assert.equal(q.state.batches.length, 1, '进行中的批次保留')
  q.abortAll()
  await tick()
  assert.equal(q.active(), false)
  q.clearFinished()
  assert.equal(q.state.batches.length, 0)
})

test('路径填入：安全字符原样，空格与引号用单引号转义，换行与控制字符只允许复制', () => {
  assert.equal(shellQuote('/etc/nginx/conf.d/a_b-1.conf'), '/etc/nginx/conf.d/a_b-1.conf')
  assert.equal(shellQuote('/data/my file.txt'), "'/data/my file.txt'")
  assert.equal(shellQuote("/data/it's.txt"), "'/data/it'\\''s.txt'")
  assert.equal(shellQuote('/data/$(rm -rf ~)'), "'/data/$(rm -rf ~)'")
  assert.equal(shellQuote('/数据/备份'), "'/数据/备份'")
  assert.equal(shellQuote('/a\nb'), null)
  assert.equal(shellQuote('/a\rb'), null)
  assert.equal(shellQuote('/a\u001b[31m'), null)
  assert.equal(shellQuote(''), null)
})

test('页面接入：上传走页面级队列，打开面板不清空，填入只限同一主机', () => {
  const panel = read('components/terminal/SftpPanel.vue')
  assert.doesNotMatch(panel, /uploads\.value = \[\]/)
  assert.match(panel, /return props\.conn \? \{ key: props\.conn\.key, name: props\.conn\.name, dir: path\.value \} : null/)
  // 按需加载后首次挂载即为打开状态：按显示状态读取目录；目录未读到时不建批
  assert.match(panel, /watch\(\s*\(\) => props\.modelValue,\s*\(v\) => \{\s*if \(v\) \{\s*onOpen\(\)/)
  assert.doesNotMatch(panel, /@open="onOpen"/)
  assert.match(panel, /if \(!target\.dir\) \{\s*ElMessage\.warning\(t\('sftp\.queue\.noDir'\)\)/)
  assert.match(panel, /props\.fillKey && props\.fillKey === key\.value && shellQuote\(e\.path\) !== null/)
  const page = read('views/Terminal.vue')
  assert.match(page, /:fill-key="activeTab\?\.status === 'connected' \? activeTab\.connKey : ''"/)
  assert.match(page, /tab\.connKey !== connKey \|\| tab\.status !== 'connected'/)
  assert.match(page, /onBeforeRouteLeave\(async \(\) => \{\s*if \(!uploadQueue\.active\(\)\)/)
})

test('uploadFormData 把 path 与 relativePaths 写在 files 之前，后端流式读取时能拿到子目录', () => {
  const file = new File(['x'], 'x.txt')
  const keys = [...uploadFormData('/data', { file, rel: 'a/x.txt' }).keys()]
  assert.deepEqual(keys, ['path', 'relativePaths', 'files'])
  // 普通文件不带相对路径
  assert.deepEqual([...uploadFormData('/data', { file, rel: 'x.txt' }).keys()], ['path', 'files'])
})

test('SFTP 读目录丢弃过期结果：切换主机或连续进入目录时旧响应不覆盖当前目录', () => {
  const panel = read('components/terminal/SftpPanel.vue')
  assert.match(panel, /const seq = \+\+loadSeq/)
  assert.match(panel, /const r = await listDir\(k, p\)\s*if \(seq !== loadSeq \|\| k !== key\.value\) \{\s*return\s*\}/)
  assert.match(panel, /sessionStorage\.setItem\(`gately-sftp-last-\$\{k\}`, r\.path\)/)
})

test('SFTP 拖入文件夹按放下时的主机与目录建批', () => {
  const panel = read('components/terminal/SftpPanel.vue')
  assert.match(panel, /async function onDrop\(e: DragEvent\) \{[\s\S]*?const target = currentTarget\(\)[\s\S]*?uploadFiles\(out, target\)\s*\}/)
  assert.match(panel, /props\.queue\.add\(target\.key, target\.name, target\.dir, list\)/)
})
