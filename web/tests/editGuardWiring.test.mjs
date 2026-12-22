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
