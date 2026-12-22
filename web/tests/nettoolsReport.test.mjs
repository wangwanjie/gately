// 网络诊断报告的单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { nettoolsReport } from '../src/nettoolsReport.ts'

const L = { heading: 'Report', task: 'Task', status: 'Status', statusText: 'Done', started: 'Start', finished: 'End', duration: 'Took', error: 'Error', output: 'Output', hosts: 'Hosts', hostColumns: 'IP\tMAC\tName\tPorts' }

test('报告包含状态、起止时间、耗时、输出与扫描结果', () => {
  const r = nettoolsReport({ title: 'Ping 1.1.1.1', status: 'done', lines: ['64 bytes', 'ok'], started: '2026-12-22T06:00:00.000Z', finished: '2026-12-22T06:00:02.500Z', tool: 'ping' }, L)
  assert.match(r, /^Report\nTask: Ping 1\.1\.1\.1\nStatus: Done\nStart: 2026-12-2\d .* [+-]\d\d:\d\d/)
  assert.match(r, /Took: 2\.5 s/)
  assert.match(r, /--- Output ---\n64 bytes\nok$/)
  const scan = nettoolsReport({ title: 'Scan', status: 'error', error: 'boom', lines: [], started: '2026-12-22T06:00:00Z', tool: 'scan', result: [{ ip: '192.168.1.2', mac: 'aa:bb', ports: [22, 80] }, { ip: '192.168.1.3' }] }, L)
  assert.match(scan, /Error: boom/)
  assert.match(scan, /--- Hosts ---\nIP\tMAC\tName\tPorts\n192\.168\.1\.2\taa:bb\t-\t22,80\n192\.168\.1\.3\t-\t-\t-$/)
  assert.doesNotMatch(scan, /End:/)
})
