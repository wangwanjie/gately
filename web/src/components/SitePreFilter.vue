<template>
  <div class="site-prefilter">
    <!-- 请求快筛位于限流与 WAF 之前，零正则开销；关闭开关时保留草稿规则不丢失 -->
    <el-form-item :label="t('siteAccess.preFilter.title')">
      <el-switch v-model="pf.enable" data-test="prefilter-toggle" />
      <div class="form-help">{{ t('siteAccess.preFilter.enableHelp') }}</div>
    </el-form-item>

    <template v-if="pf.enable">
      <el-form-item :label="t('siteAccess.preFilter.action')">
        <el-radio-group v-model="pf.action" data-test="prefilter-action">
          <el-radio-button value="">{{ t('siteAccess.preFilter.actionDefault') }}</el-radio-button>
          <el-radio-button value="close">{{ t('siteAccess.preFilter.actionClose') }}</el-radio-button>
          <el-radio-button value="403">{{ t('siteAccess.preFilter.action403') }}</el-radio-button>
          <el-radio-button value="404">{{ t('siteAccess.preFilter.action404') }}</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="t('siteAccess.preFilter.presets')">
        <div class="pf-presets">
          <el-button size="small" plain data-test="prefilter-preset-probes" @click="onPreset('probes')">
            {{ t('siteAccess.preFilter.presetProbes') }}
          </el-button>
          <el-button size="small" plain data-test="prefilter-preset-uas" @click="onPreset('uas')">
            {{ t('siteAccess.preFilter.presetUAs') }}
          </el-button>
          <el-button size="small" plain data-test="prefilter-preset-header" @click="onPreset('header')">
            {{ t('siteAccess.preFilter.presetHeader') }}
          </el-button>
        </div>
      </el-form-item>

      <el-form-item :label="t('siteAccess.preFilter.denyPaths')">
        <ListInput
          v-model="pf.denyPaths"
          type="textarea"
          :autosize="{ minRows: 1, maxRows: 3 }"
          :split="splitLinesOrCommas"
          separator=", "
          class="mono"
          :class="{ 'is-error': !!denyPathErr }"
          :placeholder="t('siteAccess.preFilter.denyPathsPlaceholder')"
          data-test="prefilter-deny-paths"
        />
        <div v-if="denyPathErr" class="pf-note is-error">
          {{ t(`siteAccess.preFilter.denyPathError.${denyPathErr.code}`, { path: denyPathErr.item }) }}
        </div>
        <div class="form-help">{{ t('siteAccess.preFilter.denyPathsHelp') }}</div>
      </el-form-item>

      <!-- URI 特征与 User-Agent 只按换行拆分：完整的 UA 与查询串里常有逗号，按逗号拆开后，
           「Mozilla/5.0 (…KHTML」这样的片段会命中几乎所有浏览器 -->
      <el-form-item :label="t('siteAccess.preFilter.denySubstrings')">
        <ListInput
          v-model="pf.denySubstrings"
          type="textarea"
          :autosize="{ minRows: 1, maxRows: 6 }"
          :split="splitLines"
          class="mono"
          :placeholder="t('siteAccess.preFilter.denySubstringsPlaceholder')"
          data-test="prefilter-deny-substrings"
        />
        <div class="form-help">{{ t('siteAccess.preFilter.denySubstringsHelp') }}</div>
      </el-form-item>

      <el-form-item :label="t('siteAccess.preFilter.denyUserAgents')">
        <ListInput
          v-model="pf.denyUserAgents"
          type="textarea"
          :autosize="{ minRows: 1, maxRows: 6 }"
          :split="splitLines"
          class="mono"
          :placeholder="t('siteAccess.preFilter.denyUserAgentsPlaceholder')"
          data-test="prefilter-deny-uas"
        />
        <div class="form-help">{{ t('siteAccess.preFilter.denyUserAgentsHelp') }}</div>
      </el-form-item>

      <el-form-item :label="t('siteAccess.preFilter.headerRules')">
        <div class="pf-list">
          <div v-for="(r, i) in pf.headerRules" :key="ruleKey(r)" class="pf-card" data-test="prefilter-header-rule">
            <div class="pf-card-head">
              <el-input
                v-model="r.path"
                :placeholder="t('siteAccess.preFilter.rulePathPlaceholder')"
                class="mono pf-path"
                :class="{ 'is-error': !!preFilterRulePathError(r.path) }"
              />
              <ListInput
                v-model="r.requiredHeaders"
                :split="splitCommasOrSpaces"
                separator=", "
                :placeholder="t('siteAccess.preFilter.requiredHeadersPlaceholder')"
                class="mono pf-headers"
                :class="{ 'is-error': r.requiredHeaders.length === 0 }"
              />
              <span class="pf-head-actions">
                <el-button
                  text
                  size="small"
                  :aria-label="isExpanded(r) ? t('siteAccess.preFilter.less') : t('siteAccess.preFilter.more')"
                  data-test="prefilter-rule-more"
                  @click="toggleExpand(r)"
                >
                  <span class="pf-more-text">{{ isExpanded(r) ? t('siteAccess.preFilter.less') : t('siteAccess.preFilter.more') }}</span>
                  <ChevronUp v-if="isExpanded(r)" class="pf-chev" />
                  <ChevronDown v-else class="pf-chev" />
                </el-button>
                <el-button
                  text
                  type="danger"
                  :icon="Trash2"
                  :aria-label="t('siteAccess.preFilter.deleteRule')"
                  @click="removeRule(i)"
                />
              </span>
            </div>

            <div v-if="isExpanded(r)" class="pf-card-extra">
              <div class="pf-extra-row">
                <span class="pf-extra-label">{{ t('siteAccess.preFilter.methodsLabel') }}</span>
                <el-select
                  v-model="r.methods"
                  multiple
                  collapse-tags
                  collapse-tags-tooltip
                  :placeholder="t('siteAccess.preFilter.methodsPlaceholder')"
                  class="pf-methods"
                >
                  <el-option v-for="m in httpMethods" :key="m" :label="m" :value="m" />
                </el-select>
              </div>
              <div class="pf-extra-row pf-extra-wide">
                <span class="pf-extra-label">{{ t('siteAccess.preFilter.exemptPathsLabel') }}</span>
                <ListInput
                  v-model="r.exemptPaths"
                  :split="splitCommasOrSpaces"
                  separator=", "
                  :placeholder="t('siteAccess.preFilter.exemptPathsPlaceholder')"
                  class="mono pf-exempt-input"
                  :class="{ 'is-error': !!firstExemptPathError(r.exemptPaths ?? []) }"
                />
              </div>
              <div class="pf-extra-row">
                <span class="pf-extra-label">{{ t('siteAccess.preFilter.exemptMethodsLabel') }}</span>
                <el-select
                  v-model="r.exemptMethods"
                  multiple
                  collapse-tags
                  collapse-tags-tooltip
                  :disabled="(r.exemptPaths?.length ?? 0) === 0"
                  :placeholder="t((r.exemptPaths?.length ?? 0) === 0 ? 'siteAccess.preFilter.exemptMethodsNeedPaths' : 'siteAccess.preFilter.exemptMethodsPlaceholder')"
                  class="pf-methods"
                >
                  <el-option v-for="m in httpMethods" :key="m" :label="m" :value="m" />
                </el-select>
              </div>
            </div>

            <div v-if="preFilterRulePathError(r.path)" class="pf-note is-error">
              {{ t(`siteAccess.preFilter.rulePathError.${preFilterRulePathError(r.path)}`) }}
            </div>
            <div v-if="firstExemptPathError(r.exemptPaths ?? [])" class="pf-note is-error">
              {{ t(`siteAccess.preFilter.rulePathError.${firstExemptPathError(r.exemptPaths ?? [])!.code}`) }}
            </div>
            <div v-if="r.requiredHeaders.length === 0" class="pf-note is-error">
              {{ t('siteAccess.preFilter.requiredHeadersEmpty') }}
            </div>
          </div>

          <div class="pf-actions">
            <el-button size="small" :icon="Plus" data-test="prefilter-rule-add" @click="addRule">
              {{ t('siteAccess.preFilter.addRule') }}
            </el-button>
          </div>
          <div v-if="pf.headerRules.length > 0" class="pf-note pf-warn" data-test="prefilter-header-spoofable">
            {{ t('siteAccess.preFilter.headerSpoofableWarn') }}
          </div>
          <div class="form-help">{{ t('siteAccess.preFilter.headerRulesHelp') }}</div>
        </div>
      </el-form-item>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDown, ChevronUp, Plus, Trash2 } from 'lucide-vue-next'
import ListInput from './ListInput.vue'
import { splitCommasOrSpaces, splitLines, splitLinesOrCommas } from '../composables/useListText'
import {
  applyPreFilterPreset,
  emptyHeaderRule,
  firstDenyPathError,
  firstExemptPathError,
  preFilterRulePathError,
  type HeaderCheckRule,
  type PreFilterSettings,
} from '../sitePreFilter'

export interface PreFilterFields {
  preFilter: PreFilterSettings
}

const httpMethods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS']

const { t } = useI18n()
const site = defineModel<PreFilterFields>('site', { required: true })
const pf = computed(() => site.value.preFilter)
const denyPathErr = computed(() => firstDenyPathError(pf.value.denyPaths))

// 展开状态与稳定行标识用 WeakMap / WeakSet 管理，不污染保存的 JSON
const keySeq = ref(0)
const rowKeys = new WeakMap<HeaderCheckRule, number>()
const expandedRows = ref(new WeakSet<HeaderCheckRule>())

function ruleKey(r: HeaderCheckRule): number {
  let k = rowKeys.get(r)
  if (k === undefined) {
    k = ++keySeq.value
    rowKeys.set(r, k)
  }
  return k
}

function isExpanded(r: HeaderCheckRule): boolean {
  return expandedRows.value.has(r)
}

function toggleExpand(r: HeaderCheckRule) {
  const next = new WeakSet<HeaderCheckRule>()
  for (const item of pf.value.headerRules) {
    if (item === r) {
      if (!expandedRows.value.has(item)) {
        next.add(item)
      }
    } else if (expandedRows.value.has(item)) {
      next.add(item)
    }
  }
  expandedRows.value = next
}

// 填有低频选项（限定方法、豁免路径/方法）的规则自动展开，避免隐藏生效中的配置
function expandAdvanced() {
  const next = new WeakSet<HeaderCheckRule>()
  for (const r of pf.value.headerRules) {
    if (
      expandedRows.value.has(r) ||
      (r.methods?.length ?? 0) > 0 ||
      (r.exemptPaths?.length ?? 0) > 0 ||
      (r.exemptMethods?.length ?? 0) > 0
    ) {
      next.add(r)
    }
  }
  expandedRows.value = next
}

watch(() => site.value, expandAdvanced, { immediate: true })

function addRule() {
  pf.value.headerRules.push(emptyHeaderRule())
}

function removeRule(i: number) {
  pf.value.headerRules.splice(i, 1)
}

function onPreset(kind: 'probes' | 'uas' | 'header') {
  applyPreFilterPreset(pf.value, kind)
  expandAdvanced()
}
</script>

<style scoped>
.site-prefilter {
  width: 100%;
}
.pf-presets {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  align-items: center;
}
/* 间距由 gap 控制，去掉相邻按钮默认的左边距，换行后左侧对齐 */
.pf-presets .el-button + .el-button {
  margin-left: 0;
}
.pf-list {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
}
.pf-card {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  padding: var(--g-space-2) var(--g-space-3);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-lighter);
}
.pf-card-head {
  display: grid;
  grid-template-columns: minmax(120px, 0.8fr) minmax(0, 1.4fr) auto;
  gap: var(--g-space-2);
  align-items: center;
}
.pf-path,
.pf-headers {
  min-width: 0;
}
.is-error :deep(.el-input__wrapper),
.is-error :deep(.el-textarea__inner) {
  box-shadow: 0 0 0 1px var(--el-color-danger) inset;
}
.pf-head-actions {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  white-space: nowrap;
}
.pf-chev {
  width: 14px;
  height: 14px;
  margin-left: var(--g-space-1);
}
.pf-card-extra {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-4);
  align-items: center;
  padding-top: var(--g-space-2);
  border-top: 1px dashed var(--el-border-color-lighter);
}
.pf-extra-row {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
}
.pf-extra-wide {
  flex: 1 1 220px;
}
.pf-extra-label {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-regular);
  white-space: nowrap;
}
.pf-methods {
  width: 160px;
}
.pf-exempt-input {
  min-width: 0;
  flex: 1;
}
.pf-note {
  font-size: var(--g-fs-sm);
  line-height: 1.5;
}
.pf-warn {
  color: var(--el-color-warning);
}
.pf-note.is-error {
  color: var(--el-color-danger);
}
.pf-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  align-items: center;
}
@media (max-width: 767.98px) {
  .pf-card-head {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .pf-headers {
    grid-column: 1 / -1;
    order: 2;
  }
  .pf-head-actions {
    order: 1;
  }
  .pf-more-text {
    display: none;
  }
  .pf-extra-row,
  .pf-methods {
    width: 100%;
  }
}
</style>
