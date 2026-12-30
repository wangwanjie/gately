<template>
  <!-- 镜像更新检查与批量升级的进度横幅：显示在容器列表上方，取代右下角的浮条 -->
  <div class="banner" :class="`is-${phase}`" role="status" aria-live="polite" data-testid="update-banner">
    <div class="b-main">
      <div class="b-text">
        <Loader v-if="phase === 'checking' || phase === 'upgrading'" :size="16" class="spin" />
        <CircleCheck v-else-if="phase === 'finished' && summary.failed === 0 && summary.skipped === 0 && !aborted" :size="16" class="ok" />
        <CircleCheck v-else-if="phase === 'checked'" :size="16" class="ok" />
        <CircleX v-else :size="16" class="bad" />
        <span class="b-title">{{ title }}</span>
      </div>
      <div class="b-ops">
        <el-button v-if="phase === 'checked' && upgradable > 0" type="primary" size="small" :icon="ArrowUpCircle" data-testid="upgrade-all" @click="emit('upgradeAll')">{{ t('dockerUpdate.upgradeAllCount', { count: upgradable }) }}</el-button>
        <el-button v-if="!readonly && phase === 'finished' && retryCount > 0" type="primary" size="small" :icon="RotateCw" data-testid="retry-failed" @click="emit('retry')">{{ t('dockerUpdate.retryFailed') }}</el-button>
        <el-popconfirm v-if="phase === 'upgrading' || phase === 'checking'" :title="t('docker.task.cancelConfirm')" width="260" @confirm="emit('cancel')">
          <template #reference>
            <el-button text size="small" type="danger" :icon="Square">{{ t('docker.task.cancel') }}</el-button>
          </template>
        </el-popconfirm>
        <!-- 批量升级默认展开状态牌，检查更新的输出默认收起 -->
        <el-button v-if="items.length" text size="small" data-testid="toggle-board" @click="showBoard = !showBoard">{{ showBoard ? t('dockerUpdate.hideItems') : t('dockerUpdate.showItems') }}</el-button>
        <el-button v-else-if="lines.length" text size="small" @click="showOutput = !showOutput">{{ showOutput ? t('dockerUpdate.hideOutput') : t('dockerUpdate.showOutput') }}</el-button>
        <el-button v-if="phase !== 'checking' && phase !== 'upgrading'" text size="small" :icon="X" :aria-label="t('common.close')" @click="emit('close')" />
      </div>
    </div>
    <div v-if="phase === 'checking' || phase === 'upgrading'" class="bar" role="progressbar" :aria-valuenow="progress" aria-valuemin="0" aria-valuemax="100">
      <div class="bar-fill" :style="{ width: progress + '%' }" />
    </div>
    <div v-if="phase === 'checking'" class="b-sub">{{ checkDone }} / {{ checkTotal }}</div>
    <div v-if="phase === 'upgrading' && summary.total > 1" class="b-sub">{{ t('dockerUpdate.pullHint') }}</div>
    <UpgradeBoard v-if="items.length && showBoard" :items="items" :can-retry="!readonly && phase === 'finished'" @retry="(id) => emit('retryOne', id)" />
    <pre v-else-if="showOutput && !items.length" class="b-lines mono">{{ lines.join('\n') || t('dockerUpdate.noOutput') }}</pre>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpCircle, CircleCheck, CircleX, Loader, RotateCw, Square, X } from 'lucide-vue-next'
import UpgradeBoard from './UpgradeBoard.vue'
import { percent, type FlowItem, type FlowSummary } from './upgradeFlow'

export type BannerPhase = 'checking' | 'checked' | 'upgrading' | 'finished' | 'error'

const { t } = useI18n()

const props = defineProps<{
  phase: BannerPhase
  checkDone: number
  checkTotal: number
  // 当前有新版本的容器数与运行中容器数
  upgradable: number
  running: number
  summary: FlowSummary
  // 任务被中断（用户取消）
  aborted: boolean
  error: string
  lines: string[]
  // 批量升级的逐个容器进度，检查更新时为空
  items: FlowItem[]
  readonly?: boolean
}>()
const emit = defineEmits<{ upgradeAll: []; retry: []; retryOne: [id: string]; cancel: []; close: [] }>()

const showOutput = ref(false)
const showBoard = ref(true)
const retryCount = computed(() => props.summary.failed + props.summary.skipped)
const progress = computed(() => (props.phase === 'checking' ? percent(props.checkDone, props.checkTotal) : percent(props.summary.finished, props.summary.total)))

const title = computed(() => {
  const s = props.summary
  switch (props.phase) {
    case 'checking':
      return t('dockerUpdate.checking')
    case 'checked':
      return props.upgradable > 0 ? t('dockerUpdate.checkedSome', { count: props.upgradable, total: props.running }) : t('dockerUpdate.checkedNone', { total: props.running })
    case 'upgrading':
      // 只数已经更新成功的，正在处理的不算
      return s.failed + s.skipped > 0 ? t('dockerUpdate.progressFailed', { done: s.done, total: s.total, failed: s.failed + s.skipped }) : t('dockerUpdate.progress', { done: s.done, total: s.total })
    case 'finished':
      if (props.aborted) {
        return t('dockerUpdate.finishedAborted', { done: s.done })
      }
      return s.failed + s.skipped > 0 ? t('dockerUpdate.finishedFailed', { done: s.done, failed: s.failed + s.skipped }) : t('dockerUpdate.finished', { done: s.done, total: s.total })
    default:
      return t('dockerUpdate.checkFailed', { error: props.error })
  }
})
</script>

<style scoped>
.banner {
  margin-bottom: var(--g-space-5);
  padding: var(--g-space-4) 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-left: 3px solid var(--el-text-color-primary);
  border-radius: var(--g-radius-sm);
  background: var(--el-bg-color);
}
.banner.is-error {
  border-left-color: var(--el-color-danger);
}
.b-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3) var(--g-space-5);
}
.b-text {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  min-width: 0;
}
.b-title {
  font-weight: 600;
  word-break: break-all;
}
.b-ops {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-3);
  margin-left: auto;
}
.b-ops .el-button + .el-button {
  margin-left: 0;
}
.b-sub {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.bar {
  height: 4px;
  margin-top: var(--g-space-3);
  border-radius: 2px;
  background: var(--el-fill-color);
  overflow: hidden;
}
.bar-fill {
  height: 100%;
  background: var(--el-text-color-primary);
  transition: width 0.3s;
}
.b-lines {
  max-height: 200px;
  margin: var(--g-space-3) 0 0;
  padding: var(--g-space-3);
  overflow: auto;
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--el-fill-color-light);
  border-radius: 6px;
}
.spin {
  color: var(--g-text-primary);
  animation: spin 1s linear infinite;
}
.ok {
  color: var(--el-color-success);
}
.bad {
  color: var(--el-color-danger);
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@media (max-width: 767.98px) {
  .b-ops {
    width: 100%;
    margin-left: 0;
  }
  .b-ops .el-button {
    min-height: 36px;
  }
}
</style>
