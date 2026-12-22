<template>
  <el-dialog
    :model-value="modelValue"
    :fullscreen="isMobile"
    width="820px"
    top="6vh"
    class="term-dialog editor-dialog"
    :close-on-click-modal="false"
    :before-close="beforeClose"
    append-to-body
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="load"
  >
    <template #header>
      <div class="e-title">
        <span class="ellipsis mono">{{ path }}</span>
        <span v-if="dirty" class="dirty">{{ t('sftp.editor.dirty') }}</span>
      </div>
    </template>
    <el-skeleton v-if="loading" :rows="6" animated />
    <el-alert v-else-if="error" type="warning" :closable="false" :title="error" show-icon />
    <textarea
      v-else
      ref="area"
      v-model="text"
      class="area mono"
      spellcheck="false"
      autocapitalize="off"
      autocomplete="off"
      wrap="off"
      @keydown="onKey"
    />
    <template #footer>
      <el-button @click="close">{{ t('common.close') }}</el-button>
      <el-button type="primary" :icon="Save" :loading="saving" :disabled="!dirty" @click="save">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Save } from 'lucide-vue-next'
import { ApiError } from '../../api'
import { useIsMobile } from '../../composables/useIsMobile'
import { useLeaveGuard } from '../../composables/useLeaveGuard'
import { askKeepEditing } from './confirmKeep'
import { baseName, post, readText } from './sftpApi'

const props = defineProps<{ modelValue: boolean; connKey: string; path: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; saved: [] }>()

const { t } = useI18n()
const isMobile = useIsMobile()
const text = ref('')
const original = ref('')
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const area = ref<HTMLTextAreaElement>()
// 修改判断以读取完成的原文为基线：读取期间与读取失败（过大、二进制）都不算修改
const dirty = computed(() => props.modelValue && !loading.value && !error.value && text.value !== original.value)
// loadGen 区分每次打开：先打开 A 再快速换成 B 时，A 迟到的读取结果不覆盖 B
let loadGen = 0

async function load() {
  const gen = ++loadGen
  const target = { key: props.connKey, path: props.path }
  loading.value = true
  error.value = ''
  text.value = ''
  original.value = ''
  try {
    const content = await readText(target.key, target.path)
    if (gen !== loadGen) {
      return
    }
    original.value = content
    text.value = content
  } catch (e) {
    if (gen !== loadGen) {
      return
    }
    if (e instanceof ApiError && e.status === 413) {
      error.value = t('sftp.editor.tooLarge')
    } else if (e instanceof ApiError && e.status === 415) {
      error.value = t('sftp.editor.binary')
    } else {
      error.value = (e as Error).message
    }
  } finally {
    if (gen === loadGen) {
      loading.value = false
    }
  }
}

// 关闭后作废进行中的读取，下次打开重新读取
watch(
  () => props.modelValue,
  (v) => {
    if (!v) {
      loadGen++
    }
  },
)

// save 写回远端文件。保存失败时保持正文、光标与滚动位置，焦点回到编辑区；
// 保存期间切换到了其他文件时，迟到的成功结果不更新当前文件的基线
async function save() {
  const gen = loadGen
  const target = { key: props.connKey, path: props.path }
  const content = text.value
  const ta = area.value
  const caret = ta ? { start: ta.selectionStart, end: ta.selectionEnd, top: ta.scrollTop, left: ta.scrollLeft } : null
  saving.value = true
  try {
    await post(target.key, 'write', { path: target.path, content })
    if (gen === loadGen) {
      original.value = content
    }
    ElMessage.success(t('common.saved'))
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
    if (gen === loadGen && caret) {
      await nextTick()
      const el = area.value
      if (el) {
        el.focus({ preventScroll: true })
        el.setSelectionRange(caret.start, caret.end)
        el.scrollTop = caret.top
        el.scrollLeft = caret.left
      }
    }
  } finally {
    saving.value = false
  }
}

function onKey(e: KeyboardEvent) {
  // Ctrl/Cmd + S 保存
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    e.preventDefault()
    if (dirty.value && !saving.value) {
      save()
    }
    return
  }
  // Tab 键插入制表符而不是切换焦点
  if (e.key === 'Tab' && !e.shiftKey && !e.ctrlKey && !e.metaKey) {
    e.preventDefault()
    const ta = e.target as HTMLTextAreaElement
    const s = ta.selectionStart
    text.value = text.value.slice(0, s) + '\t' + text.value.slice(ta.selectionEnd)
    requestAnimationFrame(() => {
      ta.selectionStart = ta.selectionEnd = s + 1
    })
  }
}

// confirmClose 有未保存修改时询问是否放弃，返回 true 表示可以关闭；父级抽屉关闭前也经过这里
async function confirmClose(): Promise<boolean> {
  if (!dirty.value) {
    return true
  }
  return askKeepEditing({
    message: t('sftp.editor.discardFile', { name: baseName(props.path) || props.path }),
    title: t('sftp.editor.discardTitle'),
    discard: t('sftp.editor.discard'),
    keep: t('sftp.editor.keepEditing'),
  })
}

// beforeClose 拦截右上角关闭、Esc 与底部「关闭」按钮：有未保存修改时先确认。
// 对话框自己关闭（右上角 X、Esc）后会发出 update:model-value，上面已转发给父组件，
// 否则父组件的可见状态仍为 true，下次打开文件时赋值不变，对话框就不会再出现。
async function beforeClose(done: () => void) {
  if (await confirmClose()) {
    done()
  }
}

function close() {
  beforeClose(() => emit('update:modelValue', false))
}

// 路由离开、刷新或关闭浏览器标签页时，有未保存的修改先询问
useLeaveGuard(() => dirty.value)

defineExpose({ confirmClose, dirty })
</script>

<style scoped>
.e-title {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  min-width: 0;
  padding-right: var(--g-space-8);
  font-size: var(--g-fs-base);
  font-weight: 600;
}
.dirty {
  flex-shrink: 0;
  font-size: var(--g-fs-sm);
  font-weight: 400;
  color: var(--el-color-warning);
}
.area {
  display: block;
  width: 100%;
  height: 60vh;
  padding: var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-blank);
  color: var(--el-text-color-primary);
  font-size: var(--g-fs-md);
  line-height: 1.55;
  resize: none;
  tab-size: 4;
  outline: none;
  white-space: pre;
  overflow: auto;
}
.area:focus {
  border-color: var(--el-color-primary);
}
@media (max-width: 767.98px) {
  .area {
    height: calc(100dvh - 190px);
    font-size: var(--g-fs-base);
  }
}
</style>
