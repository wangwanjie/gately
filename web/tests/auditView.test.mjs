// 操作审计摘要（操作者 + 动作 + 对象 + 结果）的单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { auditAction, auditObject, auditOk, auditVerb } from '../src/auditView.ts'

test('按方法与路径归类动作', () => {
  assert.equal(auditVerb({ actor: 'a', category: 'change', method: 'POST', path: '/api/ddns/tasks' }), 'create')
  assert.equal(auditVerb({ actor: 'a', category: 'change', method: 'PUT', path: '/api/ddns/tasks/k1' }), 'update')
  assert.equal(auditVerb({ actor: 'a', category: 'change', method: 'DELETE', path: '/api/ddns/tasks/k1' }), 'delete')
  assert.equal(auditVerb({ actor: 'a', category: 'change', method: 'POST', path: '/api/cron/tasks/k1/run' }), 'run')
  assert.equal(auditVerb({ actor: 'a', category: 'change', method: 'PUT', path: '/api/stun/rules/k1/enable' }), 'enable')
  assert.equal(auditVerb({ actor: 'a', category: 'access', method: 'GET', path: '/api/ntfy/server/secrets' }), 'view')
  assert.equal(auditVerb({ actor: 'a', category: 'login', status: 401 }), 'loginFailed')
  assert.equal(auditVerb({ actor: 'a', category: 'login', status: 200 }), 'login')
})

test('对象去掉模块前缀与动作词，结果按状态码判断', () => {
  assert.equal(auditObject({ actor: 'a', category: 'change', module: 'cron', method: 'POST', path: '/api/cron/tasks/k1/run' }), 'tasks/k1')
  assert.equal(auditObject({ actor: 'a', category: 'change', module: 'webservice', method: 'PUT', path: '/api/webservice/listeners/abc' }), 'listeners/abc')
  assert.equal(auditObject({ actor: 'a', category: 'change', method: 'PUT', path: '/api/system/settings' }), 'system/settings')
  assert.equal(auditObject({ actor: 'a', category: 'change', method: 'PUT', path: '/api/x/%E4%B8%AD?q=1' }), 'x/中')
  assert.equal(auditAction({ actor: 'a', category: 'change', path: '/api/cron/tasks/k1/run' }), 'run')
  assert.equal(auditOk({ actor: 'a', category: 'change', status: 403 }), false)
  assert.equal(auditOk({ actor: 'a', category: 'change' }), true)
})
