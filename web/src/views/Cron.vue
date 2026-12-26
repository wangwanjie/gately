<template>
  <div>
    <PageHeader :title="t('cron.title')" doc="modules/tools" :desc="t('cron.desc')" :icon="CalendarClock">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('groupSort.search')" />
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('cron.addTask') }}</el-button>
    </PageHeader>

    <GroupedList :gl="gl" :error="loadError" @retry="load" :compact="compact" :empty-text="t('cron.empty')">
      <template #item="{ it, item: tk, sorting, bind }">
        <EntityCard v-bind="bind" :off="!tk.enable" :compact="compact || sorting">
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <el-switch v-else :model-value="tk.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: tk.name || '-' })" @change="(v: string | number | boolean) => toggle(tk, Boolean(v))" />
          </template>
          <template #title>
            <span>{{ tk.name }}</span>
            <el-tag size="small" effect="plain">{{ tk.type === 'http' ? t('cron.typeHttp') : t('cron.typeCommand') }}</el-tag>
          </template>
          <template v-if="tk.remark" #sub>{{ tk.remark }}</template>
          <template #status>
            <StatusBadge v-bind="taskStatus(tk)" />
          </template>
          <Field :label="t('cron.schedule')" mono>{{ tk.spec }}</Field>
          <Field :label="t('cron.nextRun')">{{ tk.enable && tk.nextRun ? new Date(tk.nextRun).toLocaleString() : '-' }}</Field>
          <Field :label="t('cron.lastRun')">
            <template v-if="last(tk)">
              <span :class="last(tk)!.ok ? 'text-ok' : 'text-danger'">{{ last(tk)!.ok ? t('cron.success') : t('cron.failure') }}</span>
              <span class="meta"> · {{ new Date(last(tk)!.start).toLocaleString() }} · {{ last(tk)!.durationMs }}ms</span>
            </template>
            <span v-else class="muted">{{ t('cron.neverRun') }}</span>
          </Field>
          <Field :label="tk.type === 'http' ? t('cron.request') : t('cron.typeCommand')" mono>
            <span class="ellipsis-2">{{ tk.type === 'http' ? `${tk.http.method} ${tk.http.url}` : tk.command }}</span>
          </Field>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <template v-else #actions>
            <el-button v-if="!readonly" text size="small" :icon="Play" :disabled="tk.running" @click="runNow(tk)">{{ t('cron.runNow') }}</el-button>
            <el-button text size="small" :icon="History" @click="showHistory(tk)">{{ t('cron.history') }}</el-button>
            <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openEditor(tk)">{{ editText }}</el-button>
            <el-button v-if="!readonly" text size="small" :icon="CopyPlus" @click="openEditor(tk, true)">{{ t('common.duplicate') }}</el-button>
            <el-button text size="small" :icon="ScrollText" @click="openObjectLogs(objectTarget('cron', tk))">{{ t('logx.object.menu') }}</el-button>
            <el-popconfirm v-if="!readonly" :title="t('cron.confirmDelete')" @confirm="remove(tk)">
              <template #reference>
                <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <LogCard url="/api/cron/logs" :clearable="!readonly" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('cron.editTask') : t('cron.addTask')" width="680px" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" />
      <el-form ref="formRef" :model="editing" :rules="rules" label-width="110px" :label-position="labelPosition" :disabled="readonly">
        <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('cron.schedule')" prop="spec">
          <el-input v-model="editing.spec" class="mono" :placeholder="t('cron.specPlaceholder')" @blur="preview" />
          <div v-if="nextRuns.length" class="form-help">{{ t('cron.nextRuns', { list: nextRuns.map((d) => new Date(d).toLocaleString()).join('；') }) }}</div>
          <div v-if="specError" class="form-help text-danger">{{ specError }}</div>
        </el-form-item>
        <el-form-item :label="t('cron.type')">
          <el-radio-group v-model="editing.type">
            <el-radio-button value="command">{{ t('cron.typeCommand') }}</el-radio-button>
            <el-radio-button value="http">{{ t('cron.typeHttp') }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="editing.type === 'command'" :label="t('cron.typeCommand')">
          <el-input v-model="editing.command" type="textarea" :rows="4" class="mono" :placeholder="t('cron.commandPlaceholder')" />
        </el-form-item>
        <el-form-item v-if="editing.type === 'command'" :label="t('hookTest.label')">
          <HookTestButton kind="script" :disabled="!editing.command.trim()" :run="testTask" />
          <div class="form-help">{{ t('cron.testHelp') }}</div>
        </el-form-item>
        <WebhookEditor v-else v-model="editing.http" :variables="['time', 'taskName']" :test="testTask" />
        <el-form-item :label="t('cron.retries')">
          <el-input-number v-model="editing.retries" :min="0" :max="5" controls-position="right" @change="onRetriesChange" />
          <div class="form-help">{{ t('cron.retriesHelp') }}</div>
        </el-form-item>
        <el-form-item v-if="editing.retries > 0" :label="t('cron.retryInterval')">
          <el-input-number v-model="editing.retryInterval" :min="1" :max="3600" controls-position="right" />
          <span class="unit">{{ t('cron.seconds') }}</span>
        </el-form-item>
        <el-form-item :label="t('cron.failNotify')">
          <el-switch v-model="failNotify" />
          <div v-if="failNotify" class="form-help">
            {{ t('cron.failNotifyHelp') }}
            <router-link to="/notify">{{ t('cron.goNotify') }}</router-link>
          </div>
        </el-form-item>
        <el-form-item :label="t('cron.logOutput')">
          <el-radio-group v-model="editing.logOutput" data-test="cron-log-output">
            <el-radio-button value="all">{{ t('cron.logAll') }}</el-radio-button>
            <el-radio-button value="failure">{{ t('cron.logFailure') }}</el-radio-button>
            <el-radio-button value="none">{{ t('cron.logNone') }}</el-radio-button>
          </el-radio-group>
          <div class="form-help">{{ t('cron.logOutputHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>
        <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <el-dialog v-model="historyVisible" :title="t('cron.historyTitle')" width="760px" :fullscreen="isMobile">
      <div v-if="hasUnlogged" class="form-help unlogged" data-test="cron-unlogged">{{ t('cron.unloggedHint') }}</div>
      <el-timeline v-if="history.length">
        <el-timeline-item
          v-for="(r, i) in history"
          :key="i"
          :type="r.ok ? 'success' : 'danger'"
          :timestamp="new Date(r.start).toLocaleString() + ` · ${r.durationMs}ms` + (r.manual ? ' · ' + t('cron.manual') : '') + ((r.attempts ?? 1) > 1 ? ' · ' + t('cron.attempts', { n: r.attempts }) : '')"
        >
          <pre class="output mono">{{ r.output || t('cron.noOutput') }}</pre>
          <el-button v-if="r.rid && r.logged && historyTask" size="small" link type="primary" :icon="ScrollText" data-test="cron-run-logs" @click="openRunLogs(r)">{{ t('logx.cron.runLogs') }}</el-button>
        </el-timeline-item>
      </el-timeline>
      <EmptyState v-else :description="t('cron.noHistory')" size="md" />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { CalendarClock, CopyPlus, Eye, History, Pencil, Play, Plus, ScrollText, Trash2 } from 'lucide-vue-next'
import { objectTarget, openObjectLogs } from '../objectLogs'
import type { FormInstance, FormRules } from 'element-plus'
import { api, errorText } from '../api'
import PageHeader from '../components/PageHeader.vue'
import CompactToggle from '../components/CompactToggle.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import WebhookEditor, { type WebhookConfig } from '../components/WebhookEditor.vue'
import HookTestButton from '../components/HookTestButton.vue'
import type { HookTestResult } from '../hookTest'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { validateForm } from '../composables/useFormValidate'
import { isReadonly as readonly } from '../nav'
import EmptyState from '../components/EmptyState.vue'

interface Run {
  start: string
  durationMs: number
  ok: boolean
  output: string
  manual: boolean
  attempts?: number
  rid?: string
  // logged 为该次执行是否写过运行日志，没有写过时不显示「本次运行日志」
  logged: boolean
}

interface Task {
  key?: string
  name: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  spec: string
  type: string
  command: string
  http: WebhookConfig
  remark: string
  // retries 为失败后自动重试的次数（0 不重试），retryInterval 为两次尝试之间的秒数
  retries: number
  retryInterval: number
  // muteFail 为 true 时该任务失败不发通知；界面上的“失败通知”开关是它的反面，缺省为开
  muteFail?: boolean
  // logOutput 为执行过程写运行日志的方式，只影响日志，不影响执行历史与失败通知
  logOutput: 'all' | 'failure' | 'none'
}

interface TaskView extends Task {
  key: string
  running: boolean
  nextRun?: string
  history: Run[] | null
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
const compact = useCompactView('cron')
const { isMobile, labelPosition } = useFormLayout()
const tasks = ref<TaskView[]>([])
// 列表的搜索、分组与排序；顺序与分组的修改不影响任务的调度
const gl = useGroupedList<TaskView>({
  storageKey: 'cron.groups',
  items: () => tasks.value,
  base: '/api/cron/tasks',
  reload: load,
  matches: (tk, q) => [tk.name, tk.group ?? '', tk.remark, tk.spec, tk.command, tk.http.url].join('\n').toLowerCase().includes(q),
})
const editorVisible = ref(false)
const editing = ref<Task>(empty())
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
const nextRuns = ref<string[]>([])
const specError = ref('')
const historyVisible = ref(false)
// 当前查看执行历史的任务，用于打开某次运行的日志
const historyTask = ref<{ key: string; name: string } | null>(null)
// openRunLogs 本次运行：各次尝试、最终结果与失败通知的日志带同一个执行 ID
function openRunLogs(r: { rid?: string; start: string }) {
  const tk = historyTask.value
  if (!tk || !r.rid) {
    return
  }
  historyVisible.value = false
  openObjectLogs({ ...objectTarget('cron', tk), title: t('logx.cron.runTitle', { name: tk.name, time: new Date(r.start).toLocaleString() }), scope: { objKey: tk.key, objName: tk.name, rid: r.rid }, nameMatched: false })
}
const history = ref<Run[]>([])
// 有执行没写运行日志时，在记录顶部统一说明为什么缺少日志按钮，不逐条重复
const hasUnlogged = computed(() => history.value.some((r) => !r.logged))
const formRef = ref<FormInstance>()
const saving = ref(false)
// 编辑弹窗的未保存保护；只读查看时不拦截关闭
const editorGuard = useEditGuard({ visible: editorVisible, value: () => editing.value, disabled: () => readonly.value })
const editText = computed(() => (readonly.value ? t('viewState.view') : t('common.edit')))
const rules = computed<FormRules>(() => ({
  name: [{ required: true, whitespace: true, message: t('cron.nameRequired'), trigger: 'blur' }],
  spec: [{ required: true, whitespace: true, message: t('cron.specRequired'), trigger: 'blur' }],
}))
// 定时刷新，标签页在后台时暂停
const polling = usePolling(load, 5000)

function empty(): Task {
  return {
    name: '',
    enable: true,
    spec: '0 3 * * *',
    type: 'command',
    command: '',
    http: { enable: true, url: '', method: 'GET', headers: [], body: '', successContent: [], timeout: 0, insecureSkipVerify: false },
    remark: '',
    retries: 0,
    retryInterval: 10,
    muteFail: false,
    logOutput: 'all',
  }
}

// 失败通知开关，与后端的 muteFail 相反
const failNotify = computed({
  get: () => !editing.value.muteFail,
  set: (v: boolean) => {
    editing.value.muteFail = !v
  },
})

// 把重试次数调到大于 0 时，间隔至少为 1 秒
function onRetriesChange() {
  if (editing.value.retries > 0 && !(editing.value.retryInterval >= 1)) {
    editing.value.retryInterval = 10
  }
}

function last(tk: TaskView) {
  const h = tk.history ?? []
  return h.length ? h[h.length - 1] : undefined
}

// taskStatus 计算任务展示状态：停用的任务只显示“已停用”
function taskStatus(tk: TaskView): { type: StatusType; text: string } {
  if (tk.running) {
    return { type: 'pending', text: t('cron.running') }
  }
  if (!tk.enable) {
    return { type: 'off', text: t('cron.deactivated') }
  }
  const l = last(tk)
  if (l && !l.ok) {
    return { type: 'error', text: t('cron.lastFailed') }
  }
  return { type: 'running', text: t('cron.scheduled') }
}

async function load() {
  try {
    tasks.value = await api.get('/api/cron/tasks')
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  }
}

async function preview() {
  // 解析接口是 POST，只读账号无权调用：查看时不预览后续执行时间，避免控制台报 403
  if (readonly.value) {
    nextRuns.value = []
    specError.value = ''
    return
  }
  try {
    const r = await api.post<{ next: string[] }>('/api/cron/parse', { spec: editing.value.spec })
    nextRuns.value = r.next
    specError.value = ''
  } catch (e) {
    nextRuns.value = []
    specError.value = (e as Error).message
  }
}

// openEditor 打开编辑框：copy 为 true 时以 tk 为模板新建副本
function openEditor(tk?: TaskView, copy = false) {
  if (tk) {
    const { running: _r, nextRun: _n, history: _h, ...task } = tk
    editing.value = JSON.parse(JSON.stringify(task))
  } else {
    editing.value = empty()
  }
  copyFrom.value = null
  if (tk && copy) {
    copyFrom.value = { key: tk.key ?? '', name: tk.name }
    editing.value.key = ''
    editing.value.name = uniqueName(tk.name, tasks.value.map((x) => x.name))
  }
  editorVisible.value = true
  preview()
}

// testTask 用对话框中尚未保存的配置执行一次，不计入执行历史、不重试
function testTask() {
  return api.post<HookTestResult>('/api/cron/test', editing.value)
}

async function save() {
  // 名称与执行计划必填：未填写时就地提示并滚动到第一个出错的字段
  if (!(await validateForm(formRef.value))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = editing.value
    if (key) {
      await api.put(`/api/cron/tasks/${key}`, body)
    } else {
      await createItem('/api/cron/tasks', body, copyFrom.value)
    }
    editorVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(tk: TaskView, enable: boolean) {
  try {
    await api.put(`/api/cron/tasks/${tk.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function runNow(tk: TaskView) {
  try {
    await api.post(`/api/cron/tasks/${tk.key}/run`)
    ElMessage.success(t('cron.started'))
    window.setTimeout(load, 1000)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function showHistory(tk: TaskView) {
  history.value = [...(tk.history ?? [])].reverse()
  historyTask.value = tk
  historyVisible.value = true
}

async function remove(tk: TaskView) {
  try {
    await api.del(`/api/cron/tasks/${tk.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(() => {
  load()
  polling.start()
})
</script>

<style scoped>
.ellipsis-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.unit {
  margin-left: var(--g-space-3);
  color: var(--el-text-color-secondary);
}
.unlogged {
  margin-bottom: var(--g-space-4);
}
.output {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
  font-size: var(--g-fs-sm);
  max-height: 200px;
  overflow: auto;
  background: var(--el-fill-color-lighter);
  border: 1px solid var(--g-border);
  border-radius: 6px;
  padding: var(--g-space-3) var(--g-space-4);
}
</style>
