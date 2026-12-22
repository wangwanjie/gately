<template>
  <!-- 批量升级确认：列出确认时冻结的完整名单（按项目分组），提交的就是这份名单 -->
  <el-dialog
    :model-value="modelValue"
    :title="title"
    width="560px"
    :fullscreen="isMobile"
    append-to-body
    class="batch-dlg"
    data-testid="batch-upgrade-dialog"
    :before-close="onBeforeClose"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <template v-if="plan">
      <p class="scope" data-testid="batch-scope">{{ scopeText }}</p>
      <el-alert v-if="plan.selfIncluded" type="warning" :closable="false" show-icon class="gap" :title="t('docker.container.list.batchSelfNote')" />
      <el-alert v-if="plan.busyCount" type="warning" :closable="false" show-icon class="gap" :title="t('dockerUx.batch.busyNote', { count: plan.busyCount })" />
      <el-alert v-if="changed" type="warning" :closable="false" show-icon class="gap" :title="changed" />

      <el-collapse v-model="openGroups" class="groups">
        <el-collapse-item v-for="g in plan.groups" :key="g.project || '__none'" :name="g.project || '__none'">
          <template #title>
            <span class="g-title">{{ g.project || t('docker.container.list.standalone') }}</span>
            <span class="g-num">{{ g.rows.length }}</span>
          </template>
          <div v-for="r in g.rows" :key="r.id" class="row">
            <div class="r-main">
              <span class="r-name">{{ r.name }}</span>
              <span class="r-id mono">{{ r.short }}</span>
              <el-tag v-if="r.self" size="small" type="warning">{{ t('dockerUx.batch.selfTag') }}</el-tag>
              <el-tag v-if="r.busy" size="small" type="danger">{{ t('dockerUx.batch.busyTag') }}</el-tag>
              <el-tag v-if="r.outside" size="small" type="info">{{ t('dockerUx.batch.outsideTag') }}</el-tag>
            </div>
            <div v-if="r.reason" class="r-reason">{{ t('dockerUx.batch.lastReason', { reason: r.reason }) }}</div>
          </div>
        </el-collapse-item>
      </el-collapse>

      <!-- 重试时原容器已被重建为同名新容器：默认不纳入，由用户逐个重新勾选 -->
      <div v-if="plan.rebuilt.length" class="extra">
        <div class="extra-title">{{ t('dockerUx.batch.rebuiltTitle') }}</div>
        <el-checkbox v-for="r in plan.rebuilt" :key="r.newId" :model-value="picked.has(r.newId)" class="extra-row" @update:model-value="(v: unknown) => togglePick(r.newId, !!v)">
          <span class="r-name">{{ r.name }}</span>
          <span class="r-id mono">{{ shortCid(r.oldId) }} → {{ shortCid(r.newId) }}</span>
        </el-checkbox>
      </div>
      <div v-if="plan.missing.length" class="extra muted">{{ t('dockerUx.batch.missing', { count: plan.missing.length }) }}</div>
    </template>
    <template #footer>
      <div class="foot">
        <el-button :disabled="submitting" @click="emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" data-testid="batch-confirm" :loading="submitting" :disabled="!total || plan?.tooMany" @click="onConfirm">{{ t('dockerUx.batch.confirm', { count: total }) }}</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsMobile } from '../../composables/useIsMobile'
import { shortCid, type BatchPlan } from './batchPlan'

const { t } = useI18n()

// plan 为确认时冻结的名单；changed 为提交前复核发现名单变化时的说明；submitting 时锁住确认与关闭
const props = defineProps<{ modelValue: boolean; plan: BatchPlan | null; submitting: boolean; changed?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; confirm: [picked: Set<string>] }>()
const isMobile = useIsMobile()

const openGroups = ref<string[]>([])
// picked 为用户重新勾选的同名新容器（新 ID）
const picked = ref(new Set<string>())

// 名单变化时：有异常或自身提示的组默认展开，名单不长时全部展开
watch(
  () => props.plan,
  (p) => {
    picked.value = new Set()
    if (!p) {
      openGroups.value = []
      return
    }
    const all = p.rows.length <= 12
    openGroups.value = p.groups.filter((g) => all || g.attention).map((g) => g.project || '__none')
  },
  { immediate: true },
)

const total = computed(() => (props.plan?.ids.length ?? 0) + picked.value.size)

const title = computed(() => {
  switch (props.plan?.kind) {
    case 'all':
      return t('dockerUx.batch.titleAll')
    case 'retry':
      return t('dockerUx.batch.titleRetry')
    default:
      return t('dockerUx.batch.titleSelected')
  }
})

const scopeText = computed(() => {
  const p = props.plan
  if (!p) {
    return ''
  }
  if (p.kind === 'all') {
    return p.outside ? t('dockerUx.batch.scopeAllOutside', { count: p.ids.length, outside: p.outside }) : t('dockerUx.batch.scopeAll', { count: p.ids.length })
  }
  if (p.kind === 'retry') {
    return t('dockerUx.batch.scopeRetry', { count: p.ids.length })
  }
  return t('dockerUx.batch.scopeSelected', { count: p.ids.length })
})

function togglePick(id: string, v: boolean) {
  const s = new Set(picked.value)
  if (v) {
    s.add(id)
  } else {
    s.delete(id)
  }
  picked.value = s
}

function onConfirm() {
  if (props.submitting || !total.value) {
    return
  }
  emit('confirm', new Set(picked.value))
}

// 提交进行中不允许关闭（Esc、遮罩、右上角），避免以为已取消而请求其实已发出
function onBeforeClose(done: () => void) {
  if (!props.submitting) {
    done()
  }
}
</script>

<style scoped>
.scope {
  margin: 0 0 var(--g-space-5);
  line-height: var(--g-lh-base);
  font-weight: 600;
}
.gap {
  margin-bottom: var(--g-space-4);
}
.groups {
  border-top: none;
}
.g-title {
  font-weight: 600;
  word-break: break-all;
}
.g-num {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.row {
  padding: var(--g-space-2) 0;
}
.r-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2) var(--g-space-3);
}
.r-name {
  word-break: break-all;
}
.r-id {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.r-reason {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  word-break: break-all;
}
.extra {
  margin-top: var(--g-space-5);
}
.extra-title {
  margin-bottom: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.extra-row {
  display: flex;
  height: auto;
  margin-bottom: var(--g-space-2);
}
.extra-row :deep(.el-checkbox__label) {
  display: inline-flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.foot {
  display: flex;
  justify-content: flex-end;
  gap: var(--g-space-3);
  padding-bottom: env(safe-area-inset-bottom);
}
.foot .el-button + .el-button {
  margin-left: 0;
}
@media (max-width: 767.98px) {
  .foot .el-button {
    flex: 1;
  }
}
</style>
