<template>
  <!-- 删除或停用前的影响确认：由 confirmImpact 触发，挂在 Layout 中 -->
  <el-dialog
    :model-value="impactState.visible"
    :title="title"
    width="min(560px, 96vw)"
    append-to-body
    :fullscreen="isMobile"
    :close-on-click-modal="false"
    class="impact-dialog"
    data-test="impact-dialog"
    @close="answerImpact(false)"
  >
    <div v-if="impactState.loading" v-loading="true" class="loading" />
    <template v-else>
      <el-alert v-if="impactState.changed" type="warning" :closable="false" show-icon :title="t('explain.impact.changed')" class="note" data-test="impact-changed" />
      <el-alert v-if="impactState.failed" type="warning" :closable="false" show-icon :title="t('explain.impact.failed')" class="note" />
      <template v-if="info && hasImpact(info)">
        <p class="lead">{{ lead }}</p>
        <ImpactList :info="info" :kind="opts?.kind ?? 'waf'" :action="opts?.action" />
      </template>
      <template v-else>
        <p class="lead">{{ opts?.message || plain }}</p>
        <el-alert v-if="info?.unavailable.length" type="info" :closable="false" show-icon :title="t('explain.impact.unavailable', { modules: info.unavailable.join('、') })" />
      </template>
    </template>
    <template #footer>
      <el-button @click="answerImpact(false)">{{ t('common.cancel') }}</el-button>
      <el-button type="danger" :loading="impactState.busy" :disabled="impactState.loading" data-test="impact-confirm" @click="answerImpact(true)">
        {{ opts?.action === 'disable' ? t('explain.impact.confirmDisable') : t('explain.impact.confirmDelete') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ImpactList from './ImpactList.vue'
import { useIsMobile } from '../composables/useIsMobile'
import { answerImpact, impactState } from '../composables/useImpactConfirm'
import { hasImpact } from '../impact'

const { t } = useI18n()
const isMobile = useIsMobile()
const opts = computed(() => impactState.opts)
const info = computed(() => impactState.info)

const title = computed(() => t(opts.value?.action === 'disable' ? 'explain.impact.titleDisable' : 'explain.impact.titleDelete', { name: opts.value?.name ?? '' }))
// 通知规则没有引用方，影响是之后不再推送的事件，使用专门的引导语
const lead = computed(() => {
  const disable = opts.value?.action === 'disable'
  if (opts.value?.kind === 'notifyRule') {
    return t(disable ? 'explain.impact.leadNotifyRuleDisable' : 'explain.impact.leadNotifyRuleDelete', { name: opts.value?.name ?? '' })
  }
  return t(disable ? 'explain.impact.leadDisable' : 'explain.impact.leadDelete', { name: opts.value?.name ?? '' })
})
const plain = computed(() => t('explain.impact.plainDelete', { name: opts.value?.name ?? '' }))
</script>

<style scoped>
.loading {
  min-height: 80px;
}
.note {
  margin-bottom: var(--g-space-4);
}
.lead {
  margin: 0 0 var(--g-space-3);
  line-height: 1.7;
  overflow-wrap: anywhere;
}
</style>
