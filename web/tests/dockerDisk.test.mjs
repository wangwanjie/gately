// Docker 空间构成口径的单元测试：node --test tests/（Node 22.18+ 可直接加载 .ts）
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { diskLevel, formatSI, summarize } from '../src/views/docker/diskUsage.ts'

const usage = (over = {}) => ({
  images: { count: 3, size: 23_850_000_000, reclaimable: 16_920_000_000 },
  containers: { count: 5, size: 100_000_000, reclaimable: 0 },
  volumes: { count: 12, size: 1_800_000_000, reclaimable: 1_800_000_000 },
  buildCache: { count: 4, size: 795_200_000, reclaimable: 795_200_000 },
  unusedVolumes: [],
  ...over,
})

test('可回收占比用同一单位相除', () => {
  const s = summarize(usage())
  const img = s.rows.find((r) => r.key === 'images')
  assert.equal(Math.round(img.reclaimPct * 10) / 10, 70.9)
})

test('可安全回收不含卷，卷单独标记需要确认', () => {
  const s = summarize(usage())
  assert.equal(s.safeReclaimable, 16_920_000_000 + 795_200_000)
  assert.equal(s.volumeReclaimable, 1_800_000_000)
  assert.deepEqual(s.rows.filter((r) => r.needConfirm).map((r) => r.key), ['volumes'])
})

test('总量为 0 与未知大小不产生 NaN', () => {
  const zero = { count: 0, size: 0, reclaimable: 0 }
  const s = summarize(usage({ images: zero, containers: zero, volumes: zero, buildCache: zero }))
  assert.equal(s.total, 0)
  for (const r of s.rows) {
    assert.equal(r.share, 0)
    assert.equal(r.reclaimPct, 0)
  }
  const neg = summarize(usage({ images: { count: 1, size: -1, reclaimable: -1 } }))
  assert.ok(neg.rows.every((r) => Number.isFinite(r.share) && Number.isFinite(r.reclaimPct)))
})

test('占比不超过 100', () => {
  const s = summarize(usage({ buildCache: { count: 1, size: 10, reclaimable: 50 } }))
  assert.equal(s.rows.find((r) => r.key === 'buildCache').reclaimPct, 100)
})

test('十进制单位与 docker system df 对齐', () => {
  assert.equal(formatSI(795_200_000), '795.2 MB')
  assert.equal(formatSI(23_850_000_000), '23.9 GB')
  assert.equal(formatSI(1_800_000_000), '1.80 GB')
  assert.equal(formatSI(0), '0 B')
  assert.equal(formatSI(-1), '0 B')
})

test('磁盘水位', () => {
  assert.equal(diskLevel(usage()), undefined)
  const d = usage({ disk: { path: '/var/lib/docker', total: 402, used: 146, free: 256 } })
  assert.equal(Math.round(diskLevel(d)), 36)
  assert.equal(diskLevel(usage({ disk: { path: '/', total: 0, used: 0, free: 0 } })), undefined)
})
