// 未保存保护的接入检查（静态）：node --test tests/
// 接入 useEditGuard 的弹窗必须把 before-close 交给同一个 guard，「取消」走 guard.close()，
// 否则 Esc、遮罩或取消按钮会绕过确认直接丢掉修改。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const views = ['Web', 'DDNS', 'SSL', 'ProtoRoute', 'EasyTier', 'NetBird', 'Tailscale', 'WireGuard', 'Cron', 'Rclone', 'FileBrowser', 'Storage']

function read(name) {
  return readFileSync(fileURLToPath(new URL(`../src/views/${name}.vue`, import.meta.url)), 'utf8')
}

// guards 返回 [guard 变量名, visible 变量名]
function guards(src) {
  const out = []
  const re = /const (\w+) = useEditGuard\(\{\s*visible: (\w+)/g
  let m
  while ((m = re.exec(src))) {
    out.push([m[1], m[2]])
  }
  return out
}

// dialogTag 取出 v-model 为 visible 的 el-dialog 开始标签
function dialogTag(src, visible) {
  const re = new RegExp(`<el-dialog[^>]*v-model="${visible}"[^>]*>`, 's')
  return src.match(re)?.[0] ?? ''
}

test('各编辑弹窗都接入未保存保护：before-close 与取消按钮走同一个 guard', () => {
  for (const name of views) {
    const src = read(name)
    const list = guards(src)
    assert.ok(list.length > 0, `${name} 未接入 useEditGuard`)
    for (const [guard, visible] of list) {
      const tag = dialogTag(src, visible)
      assert.ok(tag, `${name}: 找不到 v-model="${visible}" 的对话框`)
      assert.match(tag, new RegExp(`:before-close="${guard}\\.beforeClose"`), `${name}: ${visible} 的对话框缺少 before-close`)
      assert.match(src, new RegExp(`@cancel="${guard}\\.close\\(\\)"`), `${name}: ${guard} 的取消按钮未走 close()`)
      assert.doesNotMatch(src, new RegExp(`@click="${visible} = false">\\{\\{ t\\('common\\.cancel'\\)`), `${name}: 仍有直接关闭 ${visible} 的取消按钮`)
    }
  }
})

test('编辑弹窗只读时禁用表单：接入的页面都引用只读判断并使用 EditFooter', () => {
  for (const name of views) {
    const src = read(name)
    assert.match(src, /isReadonly/, `${name} 未引用只读判断`)
    assert.match(src, /<EditFooter\b/, `${name} 未使用 EditFooter`)
    assert.match(src, /<el-form[^>]*:disabled="(readonly|isReadonly)"/s, `${name} 的编辑表单未在只读时禁用`)
  }
})

// Docker 的三个编辑器：容器表单、容器文件编辑、Compose 编辑器（组件以 v-model 传入显示状态，用可写 computed 接 guard）
test('Docker 编辑器：关闭与取消走 guard，异步读取完成后建立基线，旧请求核对目标', () => {
  const dock = (n) => readFileSync(fileURLToPath(new URL(`../src/views/docker/${n}.vue`, import.meta.url)), 'utf8')
  for (const name of ['ContainerForm', 'ContainerFiles', 'ComposeEditor']) {
    const src = dock(name)
    assert.match(src, /const guard = useEditGuard\(\{/, `${name} 未接入 useEditGuard`)
    assert.match(src, /:before-close="guard\.beforeClose"/, `${name} 缺少 before-close`)
    assert.match(src, /@click="guard\.close\(\)"/, `${name} 的取消/关闭按钮未走 guard.close()`)
    assert.match(src, /confirm: \(\) => askDiscardEdits\(/, `${name} 未写明放弃对象`)
    assert.doesNotMatch(src, /@click="emit\('update:modelValue', false\)"/, `${name} 仍有直接关闭的按钮`)
  }
  for (const name of ['ContainerForm', 'ComposeEditor']) {
    const src = dock(name)
    assert.match(src, /disabled: \(\) => loading(Detail)?\.value/, `${name} 读取期间不应算修改`)
    assert.match(src, /if \(seq !== openSeq/, `${name} 未丢弃旧请求`)
    assert.match(src, /guard\.rebase\(\)/, `${name} 读取完成后未建立基线`)
  }
  assert.match(dock('ContainerFiles'), /if \(seq !== readSeq\) \{/)
  assert.match(dock('ContainerFiles'), /disabled: \(\) => truncated\.value/)
  assert.match(dock('ContainerFiles'), /defineExpose\(\{ confirmLeave: \(\) => guard\.confirmClose\(\) \}\)/)
  // 插入示例：已有正文时先确认替换
  assert.match(dock('ComposeEditor'), /async function insertSample\(\) \{\n\s+if \(content\.value\.trim\(\) && content\.value !== sample\) \{/)
  // 放弃确认默认聚焦「继续编辑」：确认按钮是继续编辑，取消才是放弃
  const disc = readFileSync(fileURLToPath(new URL('../src/views/docker/discard.ts', import.meta.url)), 'utf8')
  assert.match(disc, /confirmButtonText: t\('dockerUx\.guard\.keepEditing'\)/)
  assert.match(disc, /return action === 'cancel'/)
})
