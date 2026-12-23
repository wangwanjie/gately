<template>
  <el-dialog
    :model-value="modelValue"
    :title="project ? t('docker.compose.editor.editTitle', { project }) : t('docker.compose.editor.newTitle')"
    width="820px"
    :fullscreen="isMobile"
    top="4vh"
    append-to-body
    destroy-on-close
    :before-close="guard.beforeClose"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="onOpen"
  >
    <div v-loading="loading">
      <el-form :label-position="labelPosition" label-width="80px" @submit.prevent>
        <el-form-item v-if="!project" :label="t('docker.compose.editor.projectName')" required>
          <el-input v-model="name" :placeholder="t('docker.compose.editor.namePlaceholder')" class="mono name" />
        </el-form-item>
        <el-form-item v-if="!project" :label="t('docker.compose.editor.dir')">
          <div class="full">
            <el-input v-model="dir" :placeholder="t('docker.compose.editor.dirPlaceholder')" class="mono" clearable />
            <div class="hint">{{ t('docker.compose.editor.dirHint') }}</div>
          </div>
        </el-form-item>
        <el-form-item v-else :label="t('docker.compose.editor.file')">
          <span class="mono path">{{ path }}</span>
          <el-tag v-if="!writable" type="warning" class="gap-l">{{ t('docker.compose.editor.readOnly') }}</el-tag>
          <el-tag v-if="guard.dirty.value" type="warning" class="gap-l" data-testid="compose-dirty">{{ t('dockerUx.compose.modified') }}</el-tag>
        </el-form-item>
        <el-form-item :label="t('docker.compose.editor.content')" class="grow">
          <div class="full">
            <div v-if="!project" class="tpl"><el-button size="small" text type="primary" @click="insertSample">{{ t('docker.compose.editor.insertSample') }}</el-button></div>
            <el-input ref="editorRef" v-model="content" type="textarea" :rows="isMobile ? 18 : 22" spellcheck="false" class="mono editor" :readonly="(!!project && !writable) || saving" placeholder="services:&#10;  app:&#10;    image: nginx" @keyup="trackCursor" @click="trackCursor" @keydown.tab.exact.prevent="indent" />
            <!-- 光标行列与基础检查：Tab 键插入两个空格；检查问题可点击定位到行，标明尚未经 docker compose 校验 -->
            <div class="ed-meta">
              <span class="mono" data-testid="compose-cursor">{{ t('dockerUx.compose.cursor', { line: cursor.line, col: cursor.col }) }}</span>
              <span>{{ t('dockerUx.compose.lintNote') }}</span>
            </div>
            <div v-if="issues.length" class="lint" role="alert" data-testid="compose-lint">
              <button v-for="(it, i) in issues" :key="i" type="button" class="lint-item" @click="gotoLine(it.line)">{{ it.line ? t('dockerUx.compose.atLine', { line: it.line, message: t(`dockerUx.compose.lint.${it.kind}`) }) : t(`dockerUx.compose.lint.${it.kind}`) }}</button>
            </div>
          </div>
        </el-form-item>
      </el-form>
    </div>
    <template #footer>
      <!-- 保存结果分开说明：已保存、应用中、已保存但未应用、未保存、结果未知；自动恢复配置（.bak）与数据回滚不是一回事 -->
      <div v-if="outcome" class="result" :class="`is-${outcome.phase}`" role="status" data-testid="compose-outcome">
        <span>{{ outcomeText }}</span>
        <el-button v-if="outcome.saved && outcome.phase !== 'applying' && project" size="small" type="primary" :loading="reapplying" @click="reapply">{{ t('dockerUx.compose.reapply') }}</el-button>
      </div>
      <div v-if="project" class="bak-note">{{ t('dockerUx.compose.backupNote') }}</div>
      <div class="foot">
        <el-button @click="guard.close()">{{ t('common.cancel') }}</el-button>
        <template v-if="project">
          <!-- 读取完成前不能保存，避免用空内容覆盖文件 -->
          <el-button :icon="Save" :loading="saving" :disabled="!writable || loading" @click="save(false)">{{ t('common.save') }}</el-button>
          <el-button type="primary" :icon="Rocket" :loading="saving" :disabled="!writable || loading" @click="save(true)">{{ t('docker.compose.editor.saveAndApply') }}</el-button>
        </template>
        <el-button v-else type="primary" :icon="Rocket" :loading="saving" @click="create">{{ t('docker.compose.editor.createAndStart') }}</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Rocket, Save } from 'lucide-vue-next'
import { api, ApiError } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import { trackTask } from './tasks'
import { useEditGuard } from '../../composables/useEditGuard'
import { askDiscardEdits, baseName } from './discard'
import { cursorPos, lineRange, lintCompose, outcomeFromError, outcomeFromResponse, verifySaved, type SaveOutcome } from './composeConfig'

const { t } = useI18n()

const props = defineProps<{ modelValue: boolean; project?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; done: [] }>()
const { isMobile, labelPosition } = useFormLayout()

const sample = `services:
  web:
    image: nginx:latest
    container_name: web
    restart: unless-stopped
    ports:
      - "8080:80"
    volumes:
      - ./html:/usr/share/nginx/html:ro
    environment:
      - TZ=Asia/Shanghai
`

const name = ref('')
const dir = ref('')
const content = ref('')
const path = ref('')
const writable = ref(true)
const loading = ref(false)
const saving = ref(false)
// openSeq 每次打开加一：切换项目时，上一个项目迟到的配置不会覆盖当前内容
let openSeq = 0

// 未保存保护：配置读取完成后建立基线；只读文件不算修改；确认文案写明文件名，默认聚焦「继续编辑」
const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})
const guard = useEditGuard({
  visible,
  value: () => ({ name: name.value, dir: dir.value, content: content.value }),
  disabled: () => loading.value || (!!props.project && !writable.value),
  confirm: () => askDiscardEdits(path.value ? baseName(path.value) : 'compose.yaml'),
})

// outcome 为最近一次保存的结果；cursor 为光标所在行列
const outcome = ref<SaveOutcome | null>(null)
const reapplying = ref(false)
const cursor = ref({ line: 1, col: 1 })
const editorRef = ref<{ textarea?: HTMLTextAreaElement } | null>(null)
const issues = computed(() => lintCompose(content.value))

const outcomeText = computed(() => {
  const o = outcome.value
  if (!o) {
    return ''
  }
  const err = o.error ?? ''
  switch (o.phase) {
    case 'saved':
      return t('dockerUx.compose.phase.saved')
    case 'applying':
      return t('dockerUx.compose.phase.applying')
    case 'checkFailed':
      return t('dockerUx.compose.phase.checkFailed', { error: err })
    case 'applyFailed':
      return t('dockerUx.compose.phase.applyFailed', { error: err })
    case 'notSaved':
      return t('dockerUx.compose.phase.notSaved', { error: err })
    default:
      return t('dockerUx.compose.phase.unknown')
  }
})

function textarea(): HTMLTextAreaElement | undefined {
  return editorRef.value?.textarea
}

function trackCursor() {
  const ta = textarea()
  if (ta) {
    cursor.value = cursorPos(content.value, ta.selectionStart)
  }
}

// indent 在编辑框里按 Tab 插入两个空格（YAML 缩进不能用 Tab）
function indent() {
  const ta = textarea()
  if (!ta || ta.readOnly) {
    return
  }
  const { selectionStart: a, selectionEnd: b } = ta
  content.value = content.value.slice(0, a) + '  ' + content.value.slice(b)
  nextTick(() => {
    ta.selectionStart = ta.selectionEnd = a + 2
    trackCursor()
  })
}

// gotoLine 选中出错的一行并滚动到可见
function gotoLine(line: number) {
  const ta = textarea()
  if (!ta || !line) {
    return
  }
  const r = lineRange(content.value, line)
  ta.focus()
  ta.setSelectionRange(r.start, r.end)
  const lh = parseFloat(getComputedStyle(ta).lineHeight) || 20
  ta.scrollTop = Math.max(0, (line - 3) * lh)
  trackCursor()
}

// reapply 重新应用已保存的版本：走 compose up，不再写文件，也不会覆盖 .bak 备份
async function reapply() {
  if (!props.project || reapplying.value) {
    return
  }
  reapplying.value = true
  try {
    const r = await api.post<{ task: string }>(`/api/docker/compose/${encodeURIComponent(props.project)}/up`)
    outcome.value = { phase: 'applying', saved: true, task: r.task }
    watchApply(r.task, props.project)
  } catch (e) {
    outcome.value = { phase: 'applyFailed', saved: true, error: (e as Error).message }
  } finally {
    reapplying.value = false
  }
}

// watchApply 跟踪应用任务：失败时提示可重新应用已保存的版本（编辑器已关闭时在任务结束后询问）
function watchApply(task: string, proj: string) {
  trackTask(task, t('docker.compose.editor.applyTask', { project: proj }), async (done) => {
    emit('done')
    if (done.status !== 'error') {
      if (visible.value && outcome.value?.task === task) {
        outcome.value = { phase: 'saved', saved: true }
      }
      return
    }
    if (visible.value && outcome.value?.task === task) {
      outcome.value = { phase: 'applyFailed', saved: true, error: done.error }
      return
    }
    try {
      await ElMessageBox.confirm(t('dockerUx.compose.applyFailedAsk', { project: proj, error: done.error ?? '' }), t('dockerUx.compose.phase.applyFailedTitle'), { type: 'warning', confirmButtonText: t('dockerUx.compose.reapply') })
    } catch {
      return
    }
    try {
      const r = await api.post<{ task: string }>(`/api/docker/compose/${encodeURIComponent(proj)}/up`)
      watchApply(r.task, proj)
    } catch (e) {
      ElMessage.error((e as Error).message)
    }
  })
}

// insertSample 插入示例：已有正文时先确认替换
async function insertSample() {
  if (content.value.trim() && content.value !== sample) {
    try {
      await ElMessageBox.confirm(t('dockerUx.guard.replaceSample'), t('docker.compose.editor.insertSample'), { type: 'warning' })
    } catch {
      return
    }
  }
  content.value = sample
}

async function onOpen() {
  name.value = ''
  dir.value = ''
  content.value = ''
  path.value = ''
  writable.value = true
  outcome.value = null
  cursor.value = { line: 1, col: 1 }
  const seq = ++openSeq
  const project = props.project
  if (!project) {
    guard.rebase()
    return
  }
  loading.value = true
  try {
    const r = await api.get<{ path: string; content: string; writable: boolean }>(`/api/docker/compose/${encodeURIComponent(project)}/config`)
    if (seq !== openSeq || project !== props.project) {
      return
    }
    path.value = r.path
    content.value = r.content
    writable.value = r.writable
  } catch (e) {
    if (seq !== openSeq) {
      return
    }
    ElMessage.error((e as Error).message)
    emit('update:modelValue', false)
  } finally {
    if (seq === openSeq) {
      loading.value = false
      guard.rebase()
    }
  }
}

async function save(apply: boolean) {
  // 先做基础检查：为空或缩进用了 Tab 时定位到第一处，不提交；缺少 services 只提示（可能用 include 等写法）
  const first = issues.value.find((i) => i.kind !== 'noServices')
  if (first) {
    ElMessage.warning(first.line ? t('dockerUx.compose.atLine', { line: first.line, message: t(`dockerUx.compose.lint.${first.kind}`) }) : t(`dockerUx.compose.lint.${first.kind}`))
    gotoLine(first.line)
    return
  }
  const proj = props.project!
  // 保存期间文本框只读：返回后以当前内容为基线、成功时直接关闭，期间再输入的内容会被当成已保存而丢掉
  const sent = content.value
  saving.value = true
  outcome.value = null
  try {
    const r = await api.put<{ task?: string; ok?: boolean; saved?: boolean; phase?: string }>(`/api/docker/compose/${encodeURIComponent(proj)}/config${apply ? '?apply=1' : ''}`, { content: sent })
    const o = outcomeFromResponse(r)
    // 已写入：以当前内容为新基线，关闭时不再询问
    guard.rebase()
    if (o.task) {
      emit('update:modelValue', false)
      watchApply(o.task, proj)
      return
    }
    ElMessage.success(t('common.saved'))
    emit('update:modelValue', false)
    emit('done')
  } catch (e) {
    const status = e instanceof ApiError ? e.status : 0
    let o = outcomeFromError(status, e instanceof ApiError ? (e.data as { saved?: boolean; phase?: string }) : undefined, (e as Error).message)
    if (o.phase === 'unknown') {
      // 断网或超时，结果未知：先重新读取核对，再决定是否需要重试
      let current: string | null = null
      try {
        current = (await api.get<{ content: string }>(`/api/docker/compose/${encodeURIComponent(proj)}/config`)).content
      } catch {
        current = null
      }
      o = { ...verifySaved(sent, current), error: o.error }
    }
    outcome.value = o
    if (o.saved) {
      // 文件已经写入：编辑内容即当前文件，更新基线；保持弹窗、文本与光标位置
      guard.rebase()
      emit('done')
    }
  } finally {
    saving.value = false
  }
}

async function create() {
  const n = name.value.trim()
  if (!/^[a-z0-9][a-z0-9_-]*$/.test(n)) {
    ElMessage.warning(t('docker.compose.editor.nameInvalid'))
    return
  }
  if (!content.value.trim()) {
    ElMessage.warning(t('docker.compose.editor.contentRequired'))
    return
  }
  const d = dir.value.trim()
  if (d && !d.startsWith('/') && !/^[A-Za-z]:[\\/]/.test(d)) {
    ElMessage.warning(t('docker.compose.editor.dirInvalid'))
    return
  }
  saving.value = true
  try {
    const r = await api.post<{ task: string }>('/api/docker/compose/projects', { name: n, content: content.value, ...(d ? { dir: d } : {}) })
    emit('update:modelValue', false)
    trackTask(r.task, t('docker.compose.editor.createTask', { name: n }), () => emit('done'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.name {
  max-width: 320px;
}
.path {
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
.hint {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}
.gap-l {
  margin-left: var(--g-space-3);
}
.full {
  width: 100%;
}
.tpl {
  margin-bottom: var(--g-space-1);
}
.editor :deep(textarea) {
  font-family: var(--g-mono);
  font-size: var(--g-fs-md);
  line-height: 1.5;
  white-space: pre;
  overflow-x: auto;
}
.ed-meta {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: var(--g-space-2) var(--g-space-4);
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  line-height: var(--g-lh-base);
  color: var(--el-text-color-secondary);
}
.lint {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--g-space-1);
  margin-top: var(--g-space-2);
}
.lint-item {
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  text-align: left;
  cursor: pointer;
}
.lint-item:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.result {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-3);
  padding: var(--g-space-3) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-color-warning-light-9);
  text-align: left;
  font-size: var(--g-fs-md);
  word-break: break-all;
}
.result.is-saved,
.result.is-applying {
  background: var(--el-color-success-light-9);
}
.result.is-notSaved {
  background: var(--el-color-danger-light-9);
}
.bak-note {
  margin-bottom: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  text-align: left;
}
.foot {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  padding-bottom: env(safe-area-inset-bottom);
}
.foot .el-button + .el-button {
  margin-left: 0;
}
@media (max-width: 767.98px) {
  .name {
    max-width: none;
  }
  .foot .el-button {
    flex: 1;
    min-height: 40px;
  }
  .editor :deep(textarea),
  .name :deep(input) {
    font-size: var(--g-fs-lg);
  }
}
</style>
