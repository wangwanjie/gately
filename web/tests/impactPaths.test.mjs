// 存储挂载与 rclone 挂载点影响确认的展示辅助：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { effectKey, fromRefs, hasImpact, inferredKey, moduleLabelKey, refsUrl } from '../src/impact.ts'

test('refsUrl 对 storage / rclone 的 key 做编码', () => {
  assert.equal(refsUrl('storage', 'a b'), '/api/system/refs/storage/a%20b')
  assert.equal(refsUrl('rclone', 'x/y'), '/api/system/refs/rclone/x%2Fy')
})

test('moduleLabelKey 覆盖文件服务、备份、证书等引用方模块，未知模块返回 null', () => {
  for (const m of ['storage', 'rclone', 'webdav', 'ftp', 'smb', 'fileusers', 'filebrowser', 'ssl', 'backup']) {
    assert.equal(moduleLabelKey(m), `explain.impact.module.${m}`)
  }
  assert.equal(moduleLabelKey('docker'), null)
  assert.equal(moduleLabelKey(''), null)
})

test('effectKey 识别挂载相关影响，删除与停用共用同一文案', () => {
  for (const e of ['backupTargetLost', 'deployLost', 'dirShared', 'mountGone']) {
    assert.equal(effectKey(e), `explain.impact.effect.${e}`)
    assert.equal(effectKey(e, 'disable'), `explain.impact.effect.${e}`)
  }
  assert.equal(effectKey('somethingElse'), null)
})

test('inferredKey：目录字段用「按目录推断」，地址推断与未推断用原文案', () => {
  for (const f of ['root', 'mounts', 'sources', 'path', 'deploys']) {
    assert.equal(inferredKey({ field: f, inferred: true }), 'explain.impact.inferredPath')
  }
  assert.equal(inferredKey({ field: 'targetAddresses', inferred: true }), 'explain.impact.inferred')
  // 未推断时（如按 key 引用的证书部署）不会显示推断标签，返回原文案也不影响
  assert.equal(inferredKey({ field: 'deploys', inferred: false }), 'explain.impact.inferred')
})

test('fromRefs + hasImpact：没有引用的挂载不弹影响列表，有引用时弹', () => {
  assert.equal(hasImpact(fromRefs({ revision: 'r', found: true, refs: [] })), false)
  assert.equal(hasImpact(fromRefs({ revision: 'r', found: true })), false)
  const one = fromRefs({ revision: 'r', found: true, refs: [{ module: 'webdav', type: 'user', key: 'a', name: 'a', field: 'root', enabled: true, inferred: true, detail: '/mnt/a', effect: 'dirShared' }] })
  assert.equal(hasImpact(one), true)
})
