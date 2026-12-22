<template>
  <!-- 未使用卷逐个确认：卷里可能是真实数据，不参与一键清理，默认不勾选任何一项 -->
  <el-dialog :model-value="modelValue" :title="t('docker.system.volDialog.title')" width="600px" :fullscreen="isMobile" append-to-body @update:model-value="(v: boolean) => emit('update:modelValue', v)" @open="onOpen">
    <!-- 两层信息：当前没有容器引用是事实；无引用不代表没有业务数据，删除前可先导出 -->
    <el-alert type="info" :closable="false" show-icon class="gap" :title="t('dockerUx.cleanup.noRefs')" />
    <el-alert type="warning" :closable="false" show-icon :title="t('docker.system.volDialog.warn')" />
    <!-- 上一次删除的结果：已删除、跳过原因与失败对象 -->
    <div v-if="result" class="result" role="status" data-testid="volume-result">
      <div>{{ t('dockerUx.cleanup.resultDeleted', { count: result.deleted.length, size: formatSI(result.freed) }) }}<span v-if="result.estimated" class="muted">{{ t('dockerUx.cleanup.estimated') }}</span></div>
      <div v-for="sk in result.skipped" :key="'s' + sk.name" class="res-skip mono">{{ t(`dockerUx.cleanup.skip.${sk.reason}`, { name: sk.name }) }}</div>
      <div v-for="f in result.failed" :key="'f' + f.name" class="res-fail mono">{{ t('dockerUx.cleanup.failedItem', { name: f.name, error: f.error }) }}</div>
    </div>
    <div v-if="volumes.length" class="tools">
      <el-checkbox :model-value="allChecked" :indeterminate="selected.length > 0 && !allChecked" @change="toggleAll">{{ t('docker.system.volDialog.selectAll') }}</el-checkbox>
      <span class="muted">{{ t('docker.system.volDialog.selected', { count: selected.length, size: formatSI(selectedSize) }) }}{{ t('dockerUx.cleanup.estimated') }}</span>
    </div>
    <el-checkbox-group v-model="selected" class="list">
      <el-checkbox v-for="v in volumes" :key="v.name" :value="v.name" class="item" data-vol>
        <span class="vol-name mono">{{ v.name }}</span>
        <el-tag v-if="v.anonymous" size="small" type="info" effect="plain">{{ t('docker.system.volDialog.anonymous') }}</el-tag>
        <el-tag v-else size="small" type="warning" effect="plain">{{ t('docker.system.volDialog.named') }}</el-tag>
        <span class="vol-size">{{ v.size < 0 ? t('common.unknown') : formatSI(v.size) }}</span>
        <!-- 删除前可先导出备份 -->
        <el-button text size="small" :icon="Download" :aria-label="t('docker.volume.export')" :title="t('docker.volume.export')" @click.stop.prevent="download(`/api/docker/volumes/${encodeURIComponent(v.name)}/export`)" />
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
import { Download, Trash2 } from 'lucide-vue-next'
import { api } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import { formatSI } from './diskUsage'
import { download } from './format'
import { recheckVolumes, summarizeCleanup, type CleanupResult } from './cleanupPlan'
import type { UnusedVolume, VolumeView } from './types'
import EmptyState from '../../components/EmptyState.vue'

// 与后端 maxUnusedVolumes 一致：列表被截断时提示用户
const LIMIT = 200

const props = defineProps<{ modelValue: boolean; volumes: UnusedVolume[] }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; deleted: [] }>()
const { t } = useI18n()
const { isMobile } = useFormLayout()
const selected = ref<string[]>([])
const busy = ref(false)
// result 为最近一次删除的结果，留在对话框里便于查看跳过与失败的对象
const result = ref<CleanupResult | null>(null)

function onOpen() {
  selected.value = []
  result.value = null
}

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
  const failed: { name: string; error: string }[] = []
  const deleted: string[] = []
  let skipped: ReturnType<typeof recheckVolumes>['skipped'] = []
  try {
    // 执行前再次核对引用：确认期间被容器使用的卷跳过，只删除仍然无引用的、确认过的卷
    let keep = names
    try {
      const fresh = (await api.get<VolumeView[]>('/api/docker/volumes')) ?? []
      const r = recheckVolumes(names, fresh)
      keep = r.keep
      skipped = r.skipped
    } catch {
      // 读不到最新列表时仍按确认的名单逐个删除，由 Docker 拒绝正在使用的卷
    }
    for (const n of keep) {
      try {
        // 不加 force：卷在确认期间被容器使用时由 Docker 拒绝删除
        await api.del(`/api/docker/volumes/${encodeURIComponent(n)}`)
        deleted.push(n)
      } catch (e) {
        // 带上 Docker 返回的原因（如 volume is in use），便于判断是否在确认期间被容器使用
        failed.push({ name: n, error: (e as Error).message })
      }
    }
  } finally {
    busy.value = false
  }
  const sizes = new Map(props.volumes.map((v) => [v.name, v.size]))
  result.value = summarizeCleanup(deleted, failed, skipped, sizes)
  if (failed.length || skipped.length) {
    ElMessage.warning(t('docker.system.volDialog.partial', { ok: deleted.length, failed: failed.length + skipped.length, names: [...failed.map((f) => f.name), ...skipped.map((s) => s.name)].join(', ') }))
  } else {
    ElMessage.success(t('docker.system.volDialog.done', { count: deleted.length }))
  }
  selected.value = []
  emit('deleted')
}
</script>

<style scoped>
.gap {
  margin-bottom: var(--g-space-3);
}
.result {
  margin-top: var(--g-space-4);
  padding: var(--g-space-3) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
  line-height: var(--g-lh-base);
}
.res-skip {
  color: var(--el-color-warning);
  word-break: break-all;
}
.res-fail {
  color: var(--el-color-danger);
  word-break: break-all;
}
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
