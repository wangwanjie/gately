<template>
  <!-- 引用与影响列表：谁在引用将被删除或停用的对象，以及删除后各自会发生什么（数据全部来自后端）；
       监听包含的站点在删除时一起删除，停用时只是无法访问，两种文案分开 -->
  <div class="impact-list" data-test="impact-list">
    <el-alert v-if="kind === 'listener' && info.contains > 0" type="warning" :closable="false" show-icon :title="t(action === 'disable' ? 'explain.impact.containsDisable' : 'explain.impact.contains', { count: info.contains })" class="note" />
    <el-alert v-if="info.unavailable.length" type="info" :closable="false" show-icon :title="t('explain.impact.unavailable', { modules: info.unavailable.map(moduleName).join('、') })" class="note" />

    <template v-if="info.refs.length">
      <div class="head">{{ t('explain.impact.refsTitle', { count: info.refs.length }) }}</div>
      <ul class="items">
        <li v-for="(r, i) in info.refs" :key="i" class="item" :class="{ off: !r.enabled }">
          <div class="line">
            <el-tag size="small" effect="plain">{{ moduleName(r.module) }}</el-tag>
            <span class="name">{{ r.name || r.key }}</span>
            <span v-if="r.parentName || r.parent" class="parent">{{ t('explain.impact.parent', { name: r.parentName || r.parent }) }}</span>
            <el-tag v-if="!r.enabled" size="small" type="info">{{ t('explain.impact.disabled') }}</el-tag>
            <el-tag v-if="r.inferred" size="small" type="warning" effect="plain" class="inferred">{{ t(inferredKey(r), { detail: r.detail ?? '' }) }}</el-tag>
          </div>
          <div v-if="effectText(r.effect)" class="effect">{{ effectText(r.effect) }}</div>
        </li>
      </ul>
    </template>

    <template v-if="info.uncovered.length">
      <div class="head">{{ t('explain.impact.uncoveredTitle', { count: info.uncovered.length }) }}</div>
      <ul class="items" data-test="impact-uncovered">
        <li v-for="ev in info.uncovered" :key="ev" class="item">
          <div class="line">
            <span class="name">{{ eventNames[ev] || ev }}</span>
            <el-tag size="small" effect="plain" class="mono">{{ ev }}</el-tag>
          </div>
        </li>
      </ul>
    </template>

    <template v-if="info.certSites.length">
      <div class="head">{{ t('explain.impact.certTitle', { count: info.certSites.length }) }}</div>
      <ul class="items">
        <li v-for="(s, i) in info.certSites" :key="i" class="item" :class="{ off: !s.enabled }">
          <div class="line">
            <span class="name">{{ s.siteName || s.site }}</span>
            <span class="parent">{{ t('explain.impact.parent', { name: s.listenerName || s.listener }) }}</span>
            <el-tag size="small" effect="plain" class="mono">{{ s.domain }}</el-tag>
            <el-tag v-if="!s.enabled" size="small" type="info">{{ t('explain.impact.disabled') }}</el-tag>
          </div>
          <div class="effect" :class="{ danger: !s.alternative }">
            {{ s.alternative ? t('explain.impact.certAlt', { name: s.alternative.name || s.alternative.key }) : t('explain.impact.certNone') }}
          </div>
        </li>
      </ul>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { eventTypeNames } from '../composables/useImpactConfirm'
import { effectKey, inferredKey, moduleLabelKey, type ImpactAction, type ImpactInfo, type ImpactKind } from '../impact'

const props = defineProps<{ info: ImpactInfo; kind: ImpactKind; action?: ImpactAction }>()

const { t, locale } = useI18n()

const eventNames = ref<Record<string, string>>({})

// 有不再推送的事件时按界面语言取事件名称（名称由后端翻译，结果已缓存）
watch(
  () => [props.info.uncovered.length, locale.value] as const,
  async ([count, lang]) => {
    if (count === 0) {
      return
    }
    eventNames.value = await eventTypeNames(lang)
  },
  { immediate: true },
)

function moduleName(id: string): string {
  const key = moduleLabelKey(id)
  return key ? t(key) : id
}

function effectText(effect: string): string {
  const key = effectKey(effect, props.action)
  return key ? t(key) : ''
}
</script>

<style scoped>
/* 推断依据可能是较长的目录：允许换行，手机上不撑出横向滚动 */
.inferred {
  max-width: 100%;
  height: auto;
  white-space: normal;
  word-break: break-all;
  line-height: var(--g-lh-base);
}
.note {
  margin-bottom: 10px;
}
.head {
  margin: 10px 0 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}
.items {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 40vh;
  overflow-y: auto;
}
.item {
  padding: 8px 10px;
  margin-bottom: 6px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  min-width: 0;
}
.item.off {
  opacity: 0.75;
}
.line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.name {
  font-weight: 500;
  overflow-wrap: anywhere;
}
.parent {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.effect {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-color-warning);
  overflow-wrap: anywhere;
}
.effect.danger {
  color: var(--el-color-danger);
}
</style>
