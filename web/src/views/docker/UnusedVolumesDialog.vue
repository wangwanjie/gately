<template>
  <!-- 未使用卷逐个确认：卷里可能是真实数据，不参与一键清理，默认不勾选任何一项 -->
  <el-dialog :model-value="modelValue" :title="t('docker.system.volDialog.title')" width="600px" :fullscreen="isMobile" append-to-body @update:model-value="(v: boolean) => emit('update:modelValue', v)" @open="selected = []">
    <el-alert type="warning" :closable="false" show-icon :title="t('docker.system.volDialog.warn')" />
    <div v-if="volumes.length" class="tools">
      <el-checkbox :model-value="allChecked" :indeterminate="selected.length > 0 && !allChecked" @change="toggleAll">{{ t('docker.system.volDialog.selectAll') }}</el-checkbox>
      <span class="muted">{{ t('docker.system.volDialog.selected', { count: selected.length, size: formatSI(selectedSize) }) }}</span>
    </div>
    <el-checkbox-group v-model="selected" class="list">
      <el-checkbox v-for="v in volumes" :key="v.name" :value="v.name" class="item" data-vol>
        <span class="vol-name mono">{{ v.name }}</span>
        <el-tag v-if="v.anonymous" size="small" type="info" effect="plain">{{ t('docker.system.volDialog.anonymous') }}</el-tag>
        <el-tag v-else size="small" type="warning" effect="plain">{{ t('docker.system.volDialog.named') }}</el-tag>
        <span class="vol-size">{{ v.size < 0 ? t('common.unknown') : formatSI(v.size) }}</span>
      </el-checkbox>
    </el-checkbox-group>
    <EmptyState v-if="!volumes.length" :description="t('docker.system.volDialog.empty')" size="sm" />
    <div v-if="volumes.length >= LIMIT" class="muted note">{{ t('docker.system.volDialog.truncated', { count: LIMIT }) }}</div>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">{{ t('common.close') }}</el-button>
      <el-button type="danger" :icon="Trash2" :disabled="!selected.length" :loading="busy" @click="remove">{{ t('docker.system.volDialog.delete', { count: selected.length }) }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Trash2 } from 'lucide-vue-next'
import { api } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import { formatSI } from './diskUsage'
import type { UnusedVolume } from './types'
import EmptyState from '../../components/EmptyState.vue'

// 与后端 maxUnusedVolumes 一致：列表被截断时提示用户
const LIMIT = 200

const props = defineProps<{ modelValue: boolean; volumes: UnusedVolume[] }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; deleted: [] }>()
const { t } = useI18n()
const { isMobile } = useFormLayout()
const selected = ref<string[]>([])
const busy = ref(false)

const allChecked = computed(() => props.volumes.length > 0 && selected.value.length === props.volumes.length)
const selectedSize = computed(() => props.volumes.filter((v) => selected.value.includes(v.name)).reduce((s, v) => s + Math.max(v.size, 0), 0))

function toggleAll(v: unknown) {
  selected.value = v ? props.volumes.map((x) => x.name) : []
}

async function remove() {
  const names = [...selected.value]
  try {
    // 名单以纯文本呈现，卷名是用户数据，不当作 HTML
    const msg = h('div', null, [
      h('div', null, t('docker.system.volDialog.confirm', { count: names.length, size: formatSI(selectedSize.value) })),
      h('div', { style: 'margin-top:8px;max-height:200px;overflow:auto;white-space:pre-line;word-break:break-all;font-family:monospace;font-size:12px' }, names.join('\n')),
    ])
    await ElMessageBox.confirm(msg, t('docker.system.volDialog.title'), { type: 'warning' })
  } catch {
    return
  }
  busy.value = true
  const failed: string[] = []
  try {
    for (const n of names) {
      try {
        // 不加 force：卷在确认期间被容器使用时由 Docker 拒绝删除
        await api.del(`/api/docker/volumes/${encodeURIComponent(n)}`)
      } catch (e) {
        // 带上 Docker 返回的原因（如 volume is in use），便于判断是否在确认期间被容器使用
        failed.push(`${n}（${(e as Error).message}）`)
      }
    }
  } finally {
    busy.value = false
  }
  if (failed.length) {
    ElMessage.error(t('docker.system.volDialog.partial', { ok: names.length - failed.length, failed: failed.length, names: failed.join(', ') }))
  } else {
    ElMessage.success(t('docker.system.volDialog.done', { count: names.length }))
  }
  selected.value = []
  emit('deleted')
}
</script>

<style scoped>
.tools {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--g-space-3);
  flex-wrap: wrap;
  margin: var(--g-space-5) 0 var(--g-space-1);
  font-size: var(--g-fs-sm);
}
.list {
  display: flex;
  flex-direction: column;
  max-height: 340px;
  overflow-y: auto;
}
.item {
  display: flex;
  align-items: center;
  height: auto;
  min-height: 40px;
  margin-right: 0;
  border-top: 1px solid var(--g-border);
}
.item :deep(.el-checkbox__label) {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  flex: 1;
  min-width: 0;
}
.vol-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.vol-size {
  font-variant-numeric: tabular-nums;
  font-size: var(--g-fs-sm);
}
.note {
  margin-top: var(--g-space-3);
  font-size: var(--g-fs-sm);
}
@media (max-width: 767.98px) {
  /* 手机端对话框全屏，列表占满剩余高度 */
  .list {
    max-height: calc(100dvh - 330px);
  }
  .item {
    min-height: 48px;
  }
}
</style>
