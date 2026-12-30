<template>
  <!-- 批量升级的状态牌：每个容器一行，牌面随阶段翻动；新容器 ID、失败原因与过程记录收在行内详情里 -->
  <ul class="board" data-testid="upgrade-board">
    <li v-for="it in items" :key="it.id" class="b-item" :class="`is-${flowStage(it)}`" :data-name="it.name" :data-stage="flowStage(it)">
      <div class="b-row">
        <button type="button" class="b-name" :aria-expanded="opened.has(it.id)" :aria-label="t('dockerUpdate.detailOf', { name: it.name })" @click="toggle(it.id)">
          <ChevronRight :size="14" class="chev" :class="{ open: opened.has(it.id) }" />
          <span class="b-text">{{ it.name }}</span>
        </button>
        <span v-if="flowStage(it) === 'pulling' && it.total" class="b-size">{{ formatBytes(it.downloaded ?? 0) }} / {{ formatBytes(it.total) }}</span>
        <el-button v-if="canRetry && (it.state === 'failed' || it.state === 'skipped')" text size="small" type="primary" :icon="RotateCw" data-testid="retry-one" @click="emit('retry', it.id)">{{ t('dockerUpdate.retryOne') }}</el-button>
        <Transition name="flip" mode="out-in">
          <el-tooltip v-if="it.state === 'done' && it.newId" :key="'done'" :content="t('dockerUpdate.copyNewId', { id: shortId(it.newId) })" placement="top">
            <button type="button" class="tile" data-testid="upgrade-tile" @click="copyId(it.newId)"><Check :size="14" />{{ t('dockerUpdate.done') }}</button>
          </el-tooltip>
          <span v-else :key="flowStage(it)" class="tile" data-testid="upgrade-tile">
            <component :is="ICONS[flowStage(it)]" :size="14" :class="{ spin: SPINNING.has(flowStage(it)) }" />{{ t(`dockerUpdate.${flowStage(it)}`) }}
          </span>
        </Transition>
      </div>
      <div v-if="opened.has(it.id)" class="b-detail" data-testid="upgrade-detail">
        <div v-if="it.newId" class="b-id">
          <span>{{ t('dockerUpdate.newId') }}</span>
          <span class="mono">{{ shortId(it.newId) }}</span>
          <el-button text size="small" :icon="Copy" @click="copyId(it.newId)">{{ t('common.copy') }}</el-button>
        </div>
        <div v-if="it.error" class="b-err">{{ it.error }}</div>
        <pre class="b-log mono">{{ (it.details ?? []).join('\n') || t('dockerUpdate.noOutput') }}</pre>
      </div>
      <!-- 失败原因不必展开就能看到 -->
      <div v-else-if="it.error" class="b-err">{{ it.error }}</div>
    </li>
  </ul>
</template>

<script setup lang="ts">
import { ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, ChevronRight, Clock, Copy, Loader, Minus, RotateCw, X } from 'lucide-vue-next'
import { copyText } from '../../composables/useClipboard'
import { formatBytes, shortId } from './format'
import { flowStage, type FlowItem, type FlowStage } from './upgradeFlow'

const { t } = useI18n()

// canRetry 为 true 时失败与跳过的行显示「重试」（任务已结束且账号可写）
defineProps<{ items: FlowItem[]; canRetry: boolean }>()
const emit = defineEmits<{ retry: [id: string] }>()

const ICONS: Record<FlowStage, Component> = { pending: Clock, running: Loader, pulling: Loader, pulled: Clock, switching: Loader, done: Check, failed: X, skipped: Minus }
const SPINNING = new Set<FlowStage>(['running', 'pulling', 'switching'])

const opened = ref(new Set<string>())

function toggle(id: string) {
  const s = new Set(opened.value)
  if (!s.delete(id)) {
    s.add(id)
  }
  opened.value = s
}

function copyId(id: string) {
  void copyText(shortId(id))
}
</script>

<style scoped>
.board {
  max-height: 360px;
  margin: var(--g-space-3) 0 0;
  padding: 0;
  overflow: auto;
  list-style: none;
}
.b-item {
  --c: var(--el-text-color-secondary);
  --bg: var(--el-fill-color);
  padding: var(--g-space-2) var(--g-space-3);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.b-item + .b-item {
  margin-top: var(--g-space-2);
}
.is-pulling,
.is-running {
  --c: var(--g-text-primary);
  --bg: var(--el-color-primary-light-9);
}
.is-pulled,
.is-switching,
.is-skipped {
  --c: var(--g-text-warning);
  --bg: var(--el-color-warning-light-9);
}
.is-done {
  --c: var(--g-text-success);
  --bg: var(--el-color-success-light-9);
}
.is-failed {
  --c: var(--g-text-danger);
  --bg: var(--el-color-danger-light-9);
}
.b-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  min-height: 32px;
}
.b-name {
  display: flex;
  flex: 1;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
  min-height: 32px;
  padding: 0;
  border: 0;
  border-radius: var(--g-radius-xs);
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.b-name:focus-visible,
.tile:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.b-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chev {
  flex-shrink: 0;
  color: var(--el-text-color-secondary);
  transition: transform var(--g-dur) var(--g-ease);
}
.chev.open {
  transform: rotate(90deg);
}
.b-size {
  flex-shrink: 0;
  font-size: var(--g-fs-sm);
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}
.tile {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: var(--g-space-2);
  height: 26px;
  padding: 0 var(--g-space-4);
  border: 0;
  border-radius: var(--g-radius-pill);
  background: var(--bg);
  color: var(--c);
  font: inherit;
  font-size: var(--g-fs-sm);
  font-weight: 500;
  white-space: nowrap;
}
button.tile {
  cursor: pointer;
}
.b-detail {
  padding: var(--g-space-2) 0 var(--g-space-2);
}
.b-id {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.b-err {
  padding-bottom: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--g-text-danger);
  word-break: break-word;
}
.is-skipped .b-err {
  color: var(--g-text-warning);
}
.b-log {
  max-height: 200px;
  margin: 0;
  overflow: auto;
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  color: var(--el-text-color-secondary);
  white-space: pre-wrap;
  word-break: break-all;
}
.spin {
  animation: spin 1s linear infinite;
}
.flip-enter-active,
.flip-leave-active {
  transition: transform var(--g-dur-fast) var(--g-ease);
}
.flip-enter-from {
  transform: perspective(200px) rotateX(-90deg);
}
.flip-leave-to {
  transform: perspective(200px) rotateX(90deg);
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@media (max-width: 767.98px) {
  .board {
    max-height: 50vh;
  }
  .b-row,
  .b-name {
    min-height: 40px;
  }
}
</style>
