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
        </el-form-item>
        <el-form-item :label="t('docker.compose.editor.content')" class="grow">
          <div class="full">
            <div v-if="!project" class="tpl"><el-button size="small" text type="primary" @click="insertSample">{{ t('docker.compose.editor.insertSample') }}</el-button></div>
            <el-input v-model="content" type="textarea" :rows="isMobile ? 18 : 22" spellcheck="false" class="mono editor" :readonly="!!project && !writable" placeholder="services:&#10;  app:&#10;    image: nginx" />
          </div>
        </el-form-item>
      </el-form>
    </div>
    <template #footer>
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
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Rocket, Save } from 'lucide-vue-next'
import { api } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import { trackTask } from './tasks'
import { useEditGuard } from '../../composables/useEditGuard'
import { askDiscardEdits, baseName } from './discard'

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
  saving.value = true
  try {
    const r = await api.put<{ task?: string; ok?: boolean }>(`/api/docker/compose/${encodeURIComponent(props.project!)}/config${apply ? '?apply=1' : ''}`, { content: content.value })
    emit('update:modelValue', false)
    if (r?.task) {
      trackTask(r.task, t('docker.compose.editor.applyTask', { project: props.project }), () => emit('done'))
    } else {
      ElMessage.success(t('common.saved'))
      emit('done')
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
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
