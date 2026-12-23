// 配置变更：重建差异摘要（敏感项只给键名或隐藏）、Compose 基础检查与定位、保存结果分阶段：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { composeProjectOf, groupChanges, specDiff } from '../src/views/docker/specDiff.ts'
import { cursorPos, lineRange, lintCompose, outcomeFromError, outcomeFromResponse, verifySaved } from '../src/views/docker/composeConfig.ts'

const base = {
  image: 'nginx:1.25', command: 'serve --token=abc', entrypoint: '', env: ['TZ=UTC', 'API_KEY=s3cret'],
  ports: [{ hostIp: '', host: 8080, container: 80, proto: 'tcp' }], volumes: [{ type: 'bind', source: '/data', target: '/usr/share/nginx/html', readOnly: false }],
  network: 'bridge', networks: [], ip: '', aliases: [], dns: [], restart: 'unless-stopped', restartMaxRetries: 0, privileged: false, capAdd: [], capDrop: [], devices: [],
  user: '', workdir: '', hostname: '', memoryMB: 0, cpus: 0, tty: false, stdinOpen: false, labels: { 'com.docker.compose.project': 'media', secret: 'x' },
}

test('未修改时没有变更', () => {
  assert.deepEqual(specDiff(base, structuredClone(base)), [])
})

test('差异按镜像、端口、挂载、网络、权限、资源分组，区分新增、删除与修改', () => {
  const next = structuredClone(base)
  next.image = 'nginx:1.27'
  next.ports = [{ hostIp: '', host: 8081, container: 80, proto: 'tcp' }]
  next.volumes[0].readOnly = true
  next.networks = ['front']
  next.privileged = true
  next.memoryMB = 512
  const g = Object.fromEntries(groupChanges(specDiff(base, next)).map((x) => [x.area, x.items.map((i) => `${i.kind}:${i.item}`)]))
  assert.deepEqual(g.image, ['changed:nginx:1.27'])
  assert.deepEqual(g.ports.sort(), ['added:8081→80/tcp', 'removed:8080→80/tcp'])
  assert.deepEqual(g.mounts, ['changed:/usr/share/nginx/html'])
  assert.deepEqual(g.network, ['added:front'])
  assert.deepEqual(g.permission, ['added:privileged'])
  assert.deepEqual(g.resources, ['added:memory'])
})

test('环境变量只给键名，命令与标签不显示内容', () => {
  const next = structuredClone(base)
  next.env = ['TZ=Asia/Shanghai', 'NEW=1']
  next.command = 'serve --token=xyz'
  next.labels = { 'com.docker.compose.project': 'media', secret: 'y' }
  const list = specDiff(base, next)
  const text = JSON.stringify(list)
  for (const leak of ['s3cret', 'Asia/Shanghai', 'xyz', 'abc', '"y"']) {
    assert.ok(!text.includes(leak), `摘要泄露了 ${leak}`)
  }
  assert.deepEqual(list.filter((c) => c.area === 'env').map((c) => `${c.kind}:${c.item}`).sort(), ['added:NEW', 'changed:TZ', 'removed:API_KEY'])
  assert.ok(list.some((c) => c.area === 'command' && c.item === ''))
  assert.ok(list.some((c) => c.area === 'labels' && c.item === ''))
  assert.equal(composeProjectOf(base.labels), 'media')
  assert.equal(composeProjectOf(undefined), '')
})

test('Compose 基础检查：空内容、Tab 缩进（定位到行）、缺少 services', () => {
  assert.deepEqual(lintCompose('  '), [{ line: 0, kind: 'empty' }])
  assert.deepEqual(lintCompose('services:\n  web:\n\timage: nginx\n'), [{ line: 3, kind: 'tab' }])
  assert.deepEqual(lintCompose('version: "3"\nx: 1\n'), [{ line: 0, kind: 'noServices' }])
  assert.deepEqual(lintCompose('services:\n  web:\n    image: nginx\n'), [])
})

test('光标行列与按行定位', () => {
  const text = 'services:\n  web:\n    image: x\n'
  assert.deepEqual(cursorPos(text, 0), { line: 1, col: 1 })
  assert.deepEqual(cursorPos(text, text.indexOf('web')), { line: 2, col: 3 })
  assert.deepEqual(lineRange(text, 3), { start: 17, end: 29 })
  assert.equal(text.slice(17, 29), '    image: x')
  assert.deepEqual(lineRange(text, 99), lineRange(text, 4))
})

test('保存结果：已保存、应用中、写入后检查失败（已保存）、未保存、断网后按重新读取核对', () => {
  assert.deepEqual(outcomeFromResponse({ ok: true }), { phase: 'saved', saved: true })
  assert.deepEqual(outcomeFromResponse({ task: 't1', saved: true, phase: 'applying' }), { phase: 'applying', saved: true, task: 't1' })
  assert.equal(outcomeFromError(400, { saved: true, phase: 'check-failed' }, '目录不存在').phase, 'checkFailed')
  assert.equal(outcomeFromError(400, { saved: false, phase: 'write-failed' }, 'read-only').saved, false)
  // 旧后端只有 error 字段：按未保存处理
  assert.equal(outcomeFromError(400, undefined, 'x').phase, 'notSaved')
  assert.equal(outcomeFromError(501, undefined, '缺少 CLI').phase, 'notSaved')
  assert.deepEqual(outcomeFromError(0, undefined, 'Failed to fetch'), { phase: 'unknown', saved: null, error: 'Failed to fetch' })
  assert.deepEqual(verifySaved('a', 'a'), { phase: 'saved', saved: true })
  assert.deepEqual(verifySaved('a', 'b'), { phase: 'notSaved', saved: false })
  assert.deepEqual(verifySaved('a', null), { phase: 'unknown', saved: null })
})

test('编辑器接线：重建前显示摘要，属于 Compose 的容器给出编辑项目配置；应用失败可重新应用已保存版本', () => {
  const read = (n) => readFileSync(fileURLToPath(new URL(`../src/views/docker/${n}`, import.meta.url)), 'utf8')
  const form = read('ContainerForm.vue')
  assert.match(form, /changeGroups\.value = groupChanges\(specDiff\(original\.value \?\? \{\}, buildSpec\(\)\)\)/)
  assert.match(form, /data-testid="edit-project"/)
  const ed = read('ComposeEditor.vue')
  assert.match(ed, /api\.post<\{ task: string \}>\(`\/api\/docker\/compose\/\$\{encodeURIComponent\(props\.project\)\}\/up`\)/)
  assert.match(ed, /if \(o\.phase === 'unknown'\) \{/)
})

test('异步加载的容器表单按显示状态初始化：挂载时已打开也会读取详情', () => {
  const form = readFileSync(fileURLToPath(new URL('../src/views/docker/ContainerForm.vue', import.meta.url)), 'utf8')
  assert.doesNotMatch(form, /@open="onOpen"/)
  assert.match(form, /watch\(\s*\(\) => props\.modelValue,\s*\(v\) => \{\s*if \(v\) \{\s*void onOpen\(\)\s*\}\s*\},\s*\{ immediate: true \},?\s*\)/)
})

test('变更摘要包含容器改名，名称留空（沿用原名）不算修改', () => {
  assert.deepEqual(specDiff({ name: 'a', image: 'x' }, { name: 'b', image: 'x' }), [{ area: 'other', kind: 'changed', item: 'name' }])
  assert.deepEqual(specDiff({ name: 'a', image: 'x' }, { name: '', image: 'x' }), [])
})

test('Compose 编辑器保存期间文本框只读，保存后的基线就是实际提交的内容', () => {
  const ed = readFileSync(fileURLToPath(new URL('../src/views/docker/ComposeEditor.vue', import.meta.url)), 'utf8')
  assert.match(ed, /v-model="content"[^>]*:readonly="\(!!project && !writable\) \|\| saving"/)
})
