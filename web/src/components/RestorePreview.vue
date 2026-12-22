<template>
  <!-- 恢复备份或回滚历史版本前的变更说明：汇总数量、按配置文件分组列出对象变化；由 changePreview 触发，挂在 Layout 中 -->
  <el-dialog
    :model-value="changePreview.visible"
    :title="t('explain.restore.title')"
    width="min(640px, 96vw)"
    append-to-body
    :fullscreen="isMobile"
    :close-on-click-modal="false"
    class="restore-preview"
    data-test="restore-preview"
    @close="answerChanges(false)"
  >
    <p v-if="changePreview.message" class="lead">{{ changePreview.message }}</p>
    <el-alert v-if="changePreview.sessionsReset" type="error" :closable="false" show-icon :title="t('explain.restore.sessionsReset')" class="note" data-test="sessions-reset" />
    <el-alert v-if="changePreview.restart" type="warning" :closable="false" show-icon :title="t('explain.restore.restart')" class="note" />

    <div class="summary" data-test="restore-summary">
      <el-tag type="success" effect="light">{{ t('explain.restore.added', { count: changePreview.summary.added }) }}</el-tag>
      <el-tag type="warning" effect="light">{{ t('explain.restore.modified', { count: changePreview.summary.modified }) }}</el-tag>
      <el-tag type="danger" effect="light">{{ t('explain.restore.removed', { count: changePreview.summary.removed }) }}</el-tag>
    </div>

    <div v-if="invalid.length" class="group">
      <el-alert v-for="f in invalid" :key="f.name" type="warning" :closable="false" show-icon :title="t('explain.restore.invalid', { name: f.name })" class="note" />
    </div>

    <div v-for="f in changed" :key="f.name" class="group">
      <div class="file">
        <span class="mono">{{ f.name }}</span>
        <el-tag size="small" :type="f.change === 'added' ? 'success' : 'warning'" effect="plain">{{ t(`explain.file.${f.change}`) }}</el-tag>
      </div>
      <ObjectChanges v-if="f.objects?.length" :objects="f.objects" />
      <div v-else class="muted">{{ t('explain.restore.noObjects') }}</div>
    </div>
    <div v-if="!changed.length && !invalid.length" class="muted">{{ t('explain.restore.nothing') }}</div>

    <details v-if="quiet.length" class="quiet">
      <summary>{{ t('explain.restore.quiet', { count: quiet.length }) }}</summary>
      <ul>
        <li v-for="f in quiet" :key="f.name">
          <span class="mono">{{ f.name }}</span>
          <span class="muted"> · {{ t(`explain.file.${f.change}`) }}</span>
        </li>
      </ul>
    </details>

    <template #footer>
      <el-button @click="answerChanges(false)">{{ t('common.cancel') }}</el-button>
      <el-button type="danger" data-test="restore-preview-confirm" @click="answerChanges(true)">{{ changePreview.confirmText }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ObjectChanges from './ObjectChanges.vue'
import { useIsMobile } from '../composables/useIsMobile'
import { answerChanges, changePreview } from '../changePreview'

const { t } = useI18n()
const isMobile = useIsMobile()

const changed = computed(() => changePreview.files.filter((f) => f.change === 'added' || f.change === 'modified'))
const invalid = computed(() => changePreview.files.filter((f) => f.change === 'invalid'))
// 没有变化或保持不变的文件折叠显示
const quiet = computed(() => changePreview.files.filter((f) => f.change === 'unchanged' || f.change === 'kept'))
</script>

<style scoped>
.lead {
  margin: 0 0 var(--g-space-4);
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.note {
  margin-bottom: var(--g-space-4);
}
.summary {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-5);
}
.group {
  margin-bottom: var(--g-space-5);
  padding: var(--g-space-3) var(--g-space-4);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
}
.file {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-2);
  font-weight: 600;
}
.muted {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.quiet {
  margin-top: var(--g-space-3);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
}
.quiet ul {
  margin: var(--g-space-2) 0 0;
  padding-left: 18px;
}
</style>
