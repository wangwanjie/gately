// Docker 首屏：错误按来源分开、引擎错误脱敏与简短原因、镜像中间省略、端口折叠，以及页头统一刷新与新建：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { nextTick } from 'vue'
import { foldPorts, redactError, shortImage, shortReason } from '../src/views/docker/engineError.ts'
import { dockerError, errors, lastOkAt, reportError } from '../src/views/docker/state.ts'

test('错误按来源分开：并行请求成功不会清掉另一处的错误；成功读取更新最后成功时间', async () => {
  reportError('dial unix /var/run/docker.sock: connect: no such file', 'engine')
  reportError('images 500', 'images')
  reportError('', 'containers')
  await nextTick()
  assert.equal(dockerError.value, 'dial unix /var/run/docker.sock: connect: no such file')
  assert.equal(errors.images, 'images 500')
  assert.ok(lastOkAt.value > 0)
  reportError('', 'engine')
  assert.equal(dockerError.value, '')
  assert.equal(errors.images, 'images 500', '引擎恢复不清掉镜像接口自己的错误')
  reportError('', 'images')
  assert.equal(errors.images, undefined)
})

test('技术详情脱敏：URL 账号密码、口令、令牌与 Bearer 均隐藏', () => {
  const raw = 'Get "tcp://admin:S3cret@10.0.0.2:2376/info": password=abc token: xyz Authorization: Bearer eyJhbGci.abc'
  const r = redactError(raw)
  for (const leak of ['S3cret', 'abc ', 'xyz', 'eyJhbGci']) {
    assert.ok(!r.includes(leak), `${leak} 未脱敏：${r}`)
  }
  assert.ok(r.includes('tcp://***:***@10.0.0.2:2376'))
  assert.equal(shortReason('\nfirst line\nsecond'), 'first line')
  assert.equal(shortReason('x'.repeat(200), 20).length, 20)
})

test('镜像中间省略保留镜像名与标签；端口超过两个折叠', () => {
  assert.equal(shortImage('nginx:latest'), 'nginx:latest')
  assert.equal(shortImage('registry.example.com/media/team/web-api:1.4.2'), 'registry.example.com/…/web-api:1.4.2')
  const long = shortImage('registry.very-long-company-domain.example.com/a/b/c/super-long-image-name:2026.12.22-build-1234', 40)
  assert.ok(long.length <= 40 && long.endsWith('2026.12.22-build-1234'), long)
  assert.equal(shortImage('img@sha256:' + 'a'.repeat(64)), 'img@sha256:' + 'a'.repeat(12))
  assert.equal(shortImage('sha256:' + 'b'.repeat(64)), 'sha256:' + 'b'.repeat(12))
  assert.deepEqual(foldPorts(['1', '2']), { shown: ['1', '2'], more: 0 })
  assert.deepEqual(foldPorts(['1', '2', '3', '4', '5']), { shown: ['1', '2'], more: 3 })
  assert.deepEqual(foldPorts(null), { shown: [], more: 0 })
})

test('页头统一刷新与新建：各标签不再有自己的刷新与新建按钮，并暴露 reload/create', () => {
  const dir = fileURLToPath(new URL('../src/views/docker/', import.meta.url))
  for (const name of ['ContainersTab', 'ComposeTab', 'ImagesTab', 'NetworksTab', 'VolumesTab']) {
    const src = readFileSync(dir + name + '.vue', 'utf8')
    const tpl = src.slice(0, src.indexOf('<script'))
    assert.doesNotMatch(tpl, /@click="load"/, `${name} 仍有自己的刷新按钮`)
    assert.match(src, /defineExpose\(\{ reload: load, create: /, `${name} 未暴露 create`)
  }
  assert.ok(readdirSync(dir).includes('EngineErrorPanel.vue'))
  const page = readFileSync(fileURLToPath(new URL('../src/views/Docker.vue', import.meta.url)), 'utf8')
  assert.match(page, /<EngineErrorPanel v-if="dockerError"/)
  assert.equal((page.match(/t\('common\.refresh'\)/g) ?? []).length, 1)
})
