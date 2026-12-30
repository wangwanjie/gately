// 国家与 ASN 多选框的输入解析与选项：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { asnOptions, asnText, COUNTRY_CODES, countryOptions, parseASNList, parseCountryList } from '../src/geoPresets.ts'

test('国家代码列表完整且不重复', () => {
  assert.equal(COUNTRY_CODES.length, 250) // ISO 3166-1 的 249 个代码与 XK
  assert.equal(new Set(COUNTRY_CODES).size, COUNTRY_CODES.length)
})

test('parseCountryList 拆分多种分隔符并去重，混入其他内容时返回 null', () => {
  assert.deepEqual(parseCountryList('cn, HK US，cn'), ['CN', 'HK', 'US'])
  assert.equal(parseCountryList('Spain'), null)
  assert.equal(parseCountryList(' , '), null)
})

test('输入国家名时第一个选项是该国家，回车即可选中', () => {
  assert.equal(countryOptions('西班牙', [], 'zh-CN')[0].value, 'ES')
  assert.equal(countryOptions('spain', [], 'en')[0].value, 'ES')
  // Australia、Cyprus 等名称也含 us，代码一致的优先
  assert.equal(countryOptions('us', [], 'en')[0].value, 'US')
  assert.deepEqual(countryOptions('不存在的国家', [], 'zh-CN'), [])
})

test('输入多个代码时给出合并选项', () => {
  assert.equal(countryOptions('cn, hk', [], 'zh-CN')[0].value, 'CN,HK')
})

test('有关键词时不列出不匹配的已选项，避免回车误取消', () => {
  assert.deepEqual(countryOptions('不存在的国家', ['ES'], 'zh-CN'), [])
  assert.deepEqual(asnOptions('zzz', [], ['64500'], {}), [])
  assert.equal(countryOptions('', ['ZZ'], 'zh-CN').at(-1).value, 'ZZ')
  assert.equal(asnOptions('', [], ['64500'], {}).at(-1).value, '64500')
})

test('parseASNList 只接受 32 位以内的正整数', () => {
  assert.deepEqual(parseASNList('AS15169, 13335 as13335'), [15169, 13335])
  assert.deepEqual(parseASNList('4294967295'), [4294967295])
  for (const bad of ['0', '4294967296', '-1', 'google', '15169 google', '']) {
    assert.equal(parseASNList(bad), null, bad)
  }
})

test('ASN 选项：输入编号排最前，检索不到时不显示无关预设', () => {
  assert.equal(asnOptions('as64500', [], [], {})[0].value, '64500')
  assert.equal(asnOptions('google', [{ number: 15169, org: 'Google LLC' }], [], {})[0].label, 'AS15169 · Google LLC')
  assert.deepEqual(asnOptions('zzz', [], [], {}), [])
  // 没有导入数据库时按预设名称匹配
  assert.equal(asnOptions('hetz', [], [], {})[0].value, '24940')
  // 标签优先显示已查到的组织名
  assert.equal(asnText('64500', { 64500: 'Example' }), 'AS64500 · Example')
  assert.equal(asnText('64500', {}), 'AS64500')
  assert.equal(asnOptions('1,2', [], [], {})[0].value, '1,2')
})
