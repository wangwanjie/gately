<template>
  <div class="site-ratelimit">
    <!-- 整站默认限流与按路径限流各有开关，停用的部分保留设置 -->
    <el-form-item :label="t('siteTraffic.rateLimit')">
      <div class="rl-toggles">
        <el-checkbox :model-value="siteDefaultOn" data-test="ratelimit-default-toggle" @change="toggleDefault(!siteDefaultOn)">
          {{ t('siteTraffic.rateLimitSiteDefault') }}
        </el-checkbox>
        <el-checkbox :model-value="pathRulesOn" data-test="ratelimit-rules-toggle" @change="toggleRules(!pathRulesOn)">
          {{ t('siteTraffic.rateLimitRules') }}
        </el-checkbox>
      </div>
      <div class="form-help">{{ t('siteTraffic.rateLimitSiteDefaultHelp') }}</div>
    </el-form-item>

    <template v-if="siteDefaultOn">
      <el-form-item :label="t('siteTraffic.requestRate')">
        <div class="rl-default-row">
          <span class="rl-num">
            <el-input-number v-model="site.rateLimit.rate" :min="0" :step="1" :precision="1" controls-position="right" class="w-110" />
            <span class="rl-unit">{{ t('siteTraffic.perSecond') }}</span>
          </span>
          <span class="rl-num">
            <span class="rl-label">{{ t('siteTraffic.burst') }}</span>
            <el-input-number v-model="site.rateLimit.burst" :min="0" controls-position="right" class="w-100" />
          </span>
          <span class="rl-num">
            <span class="rl-label">{{ t('siteTraffic.maxConns') }}</span>
            <el-input-number v-model="site.rateLimit.maxConns" :min="0" controls-position="right" class="w-100" />
          </span>
        </div>
        <div class="form-help">{{ t('siteTraffic.maxConnsHelp') }}</div>
      </el-form-item>
    </template>

    <!-- 按路径限流规则：默认仅展示高频字段，低频（方法、并发上限）收进每行“更多” -->
    <el-form-item v-if="pathRulesOn" :label="t('siteTraffic.rateLimitRules')">
      <div class="rl-list">
        <div v-for="(r, i) in site.rateLimit.rules" :key="ruleKey(r)" class="rl-card" data-test="ratelimit-rule">
          <div class="rl-card-head">
            <el-input
              v-model="r.path"
              :placeholder="t('siteTraffic.rateLimitPathPlaceholder')"
              class="mono rl-path"
              :class="{ 'is-error': !!cachePathError(r.path) }"
            />
            <span class="rl-head-actions">
              <el-button
                text
                size="small"
                :aria-label="isExpanded(r) ? t('siteTraffic.rateLimitLess') : t('siteTraffic.rateLimitMore')"
                data-test="ratelimit-rule-more"
                @click="toggleExpand(r)"
              >
                <span class="rl-more-text">{{ isExpanded(r) ? t('siteTraffic.rateLimitLess') : t('siteTraffic.rateLimitMore') }}</span>
                <ChevronUp v-if="isExpanded(r)" class="rl-chev" />
                <ChevronDown v-else class="rl-chev" />
              </el-button>
              <el-button
                text
                type="danger"
                :icon="Trash2"
                :aria-label="t('siteTraffic.deleteRule')"
                @click="removeRule(i)"
              />
            </span>
          </div>

          <div class="rl-card-main">
            <el-select
              :model-value="rlKeyMode(r.keyBy)"
              class="rl-scope"
              data-test="ratelimit-key-mode"
              @update:model-value="(m: RateLimitKeyMode) => setRlKeyMode(r, m)"
            >
              <el-option :label="t('siteTraffic.rateLimitKeyIp')" value="ip" />
              <el-option :label="t('siteTraffic.rateLimitKeySubnet')" value="subnet" />
              <el-option :label="t('siteTraffic.rateLimitKeyGlobal')" value="global" />
              <el-option :label="t('siteTraffic.rateLimitKeyHeader')" value="header" />
              <el-option :label="t('siteTraffic.rateLimitKeyCookie')" value="cookie" />
            </el-select>
            <el-input
              v-if="rlKeyMode(r.keyBy) === 'header' || rlKeyMode(r.keyBy) === 'cookie'"
              :model-value="rlKeyName(r.keyBy)"
              :placeholder="rlKeyMode(r.keyBy) === 'header' ? t('siteTraffic.rateLimitHeaderPlaceholder') : t('siteTraffic.rateLimitCookiePlaceholder')"
              class="mono rl-keyname"
              :class="{ 'is-error': !rlKeyName(r.keyBy).trim() }"
              @update:model-value="(v: string) => setRlKeyName(r, v)"
            />
            <span class="rl-num">
              <el-input-number v-model="r.rate" :min="0" :step="1" :precision="1" controls-position="right" class="w-100" />
              <span class="rl-unit">{{ t('siteTraffic.perSecond') }}</span>
            </span>
            <span class="rl-num">
              <span class="rl-label">{{ t('siteTraffic.burst') }}</span>
              <el-input-number v-model="r.burst" :min="0" controls-position="right" class="w-90" />
            </span>
          </div>

          <div v-if="isExpanded(r)" class="rl-card-extra">
            <span class="rl-extra-item">
              <span class="rl-label">{{ t('siteTraffic.rateLimitMethodsLabel') }}</span>
              <el-select
                v-model="r.methods"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :placeholder="t('siteTraffic.rateLimitMethodsPlaceholder')"
                class="w-160"
              >
                <el-option v-for="m in httpMethods" :key="m" :label="m" :value="m" />
              </el-select>
            </span>
            <span class="rl-extra-item">
              <span class="rl-label">{{ t('siteTraffic.maxConns') }}</span>
              <el-input-number v-model="r.maxConns" :min="0" controls-position="right" class="w-100" />
            </span>
          </div>

          <div v-if="cachePathError(r.path)" class="rl-note is-error">{{ t(`siteTraffic.cachePathError.${cachePathError(r.path)}`) }}</div>
          <div v-if="(rlKeyMode(r.keyBy) === 'header' || rlKeyMode(r.keyBy) === 'cookie') && !rlKeyName(r.keyBy).trim()" class="rl-note is-error">
            {{ t('siteTraffic.rateLimitKeyNameEmpty') }}
          </div>
          <div v-else-if="rlKeyMode(r.keyBy) === 'header' || rlKeyMode(r.keyBy) === 'cookie'" class="rl-note rl-warn" data-test="ratelimit-spoofable">
            {{ t('siteTraffic.rateLimitKeySpoofable') }}
          </div>
        </div>

        <div class="rl-actions">
          <el-button size="small" :icon="Plus" data-test="ratelimit-rule-add" @click="addRule">{{ t('siteTraffic.addRule') }}</el-button>
          <el-button size="small" plain data-test="ratelimit-preset-login" @click="applyPreset('login')">
            {{ t('siteTraffic.rateLimitPresetLogin') }}
          </el-button>
          <el-button size="small" plain data-test="ratelimit-preset-public" @click="applyPreset('public')">
            {{ t('siteTraffic.rateLimitPresetPublic') }}
          </el-button>
        </div>
        <div class="form-help">{{ t('siteTraffic.rateLimitRulesHelp') }}</div>
      </div>
    </el-form-item>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDown, ChevronUp, Plus, Trash2 } from 'lucide-vue-next'
import { cachePathError } from '../cachePath'
import { rateLimitRulesOn, rateLimitSiteOn, setRateLimitSwitches, type RateLimitRule, type RateLimitSettings } from '../siteRateLimit'

export interface RateLimitFields {
  rateLimit: RateLimitSettings
}

type RateLimitKeyMode = 'ip' | 'subnet' | 'global' | 'header' | 'cookie'

const httpMethods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS']

const { t } = useI18n()
const site = defineModel<RateLimitFields>('site', { required: true })

// 两个开关的状态直接由保存的设置得出，换算见 siteRateLimit.ts
const siteDefaultOn = computed(() => rateLimitSiteOn(site.value.rateLimit))
const pathRulesOn = computed(() => rateLimitRulesOn(site.value.rateLimit))

// 展开状态与稳定行标识用 WeakMap 管理，不污染保存的 JSON
const keySeq = ref(0)
const rowKeys = new WeakMap<RateLimitRule, number>()
const expandedRows = ref(new WeakSet<RateLimitRule>())

function ruleKey(r: RateLimitRule): number {
  let k = rowKeys.get(r)
  if (k === undefined) {
    k = ++keySeq.value
    rowKeys.set(r, k)
  }
  return k
}

function isExpanded(r: RateLimitRule): boolean {
  return expandedRows.value.has(r)
}

function toggleExpand(r: RateLimitRule) {
  const next = new WeakSet<RateLimitRule>()
  for (const item of site.value.rateLimit.rules) {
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

// expandAdvanced 展开填有低频选项（方法、并发上限）的规则，避免隐藏生效中的限制
function expandAdvanced() {
  const next = new WeakSet<RateLimitRule>()
  for (const r of site.value.rateLimit.rules) {
    if (expandedRows.value.has(r) || (r.methods?.length ?? 0) > 0 || r.maxConns > 0) {
      next.add(r)
    }
  }
  expandedRows.value = next
}

watch(() => site.value, expandAdvanced, { immediate: true })

function toggleDefault(on: boolean) {
  const rl = site.value.rateLimit
  if (on && rl.rate <= 0 && rl.maxConns <= 0) {
    rl.rate = 10
    rl.burst = 20
  }
  setRateLimitSwitches(rl, on, pathRulesOn.value)
}

function toggleRules(on: boolean) {
  const rl = site.value.rateLimit
  const siteOn = siteDefaultOn.value
  if (on && rl.rules.length === 0) {
    rl.rules.push(blankRule())
  }
  setRateLimitSwitches(rl, siteOn, on)
}

function blankRule(): RateLimitRule {
  return { path: '', methods: [], keyBy: '', rate: 1, burst: 5, maxConns: 0 }
}

function addRule() {
  site.value.rateLimit.rules.push(blankRule())
}

function removeRule(i: number) {
  const rl = site.value.rateLimit
  const siteOn = siteDefaultOn.value
  rl.rules.splice(i, 1)
  // 删掉最后一条规则等于关闭按路径限流
  setRateLimitSwitches(rl, siteOn, rl.rules.length > 0)
}

function applyPreset(kind: 'login' | 'public') {
  const rl = site.value.rateLimit
  // 勾选时自动添加、还没填路径的空规则由预设替换，否则保存时会因路径为空被拒绝
  rl.rules = rl.rules.filter((r) => r.path.trim() !== '')
  if (kind === 'login') {
    rl.rules.push(
      { path: '/api/login', methods: ['POST'], keyBy: '', rate: 1, burst: 5, maxConns: 0 },
      { path: '/api/login', methods: ['POST'], keyBy: 'global', rate: 20, burst: 40, maxConns: 0 },
    )
  } else {
    rl.rules.push(
      { path: '/api/public/*', methods: [], keyBy: '', rate: 5, burst: 15, maxConns: 0 },
      { path: '/api/public/*', methods: [], keyBy: 'global', rate: 50, burst: 100, maxConns: 0 },
    )
  }
  expandAdvanced()
}

function rlKeyMode(keyBy?: string): RateLimitKeyMode {
  const s = (keyBy ?? '').trim().toLowerCase()
  if (s === 'subnet' || s === 'global') {
    return s
  }
  if (s.startsWith('header:')) {
    return 'header'
  }
  if (s.startsWith('cookie:')) {
    return 'cookie'
  }
  return 'ip'
}

function rlKeyName(keyBy?: string): string {
  const s = (keyBy ?? '').trim()
  const idx = s.indexOf(':')
  return idx >= 0 ? s.slice(idx + 1) : ''
}

function setRlKeyMode(r: RateLimitRule, mode: RateLimitKeyMode) {
  if (mode === 'ip') {
    r.keyBy = ''
  } else if (mode === 'subnet' || mode === 'global') {
    r.keyBy = mode
  } else {
    const prev = rlKeyName(r.keyBy)
    r.keyBy = `${mode}:${prev}`
  }
}

function setRlKeyName(r: RateLimitRule, name: string) {
  const mode = rlKeyMode(r.keyBy)
  if (mode === 'header' || mode === 'cookie') {
    r.keyBy = `${mode}:${name}`
  }
}
</script>

<style scoped>
.rl-toggles {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-5);
  align-items: center;
}
.rl-default-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-5);
  align-items: center;
}
.rl-list {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
}
.rl-card {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  padding: var(--g-space-2) var(--g-space-3);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--g-radius-sm);
}
.rl-card-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: var(--g-space-2);
  align-items: center;
}
.rl-path {
  min-width: 0;
}
.rl-path.is-error :deep(.el-input__wrapper),
.rl-keyname.is-error :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--el-color-danger) inset;
}
.rl-head-actions {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  white-space: nowrap;
}
.rl-chev {
  width: 14px;
  height: 14px;
  margin-left: var(--g-space-1);
}
.rl-card-main {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-3);
  align-items: center;
}
.rl-scope {
  width: 170px;
}
.rl-keyname {
  width: 150px;
}
.rl-num {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  white-space: nowrap;
}
.rl-label,
.rl-unit {
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
}
.rl-card-extra {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-5);
  align-items: center;
  padding-top: var(--g-space-2);
  border-top: 1px dashed var(--el-border-color-lighter);
}
.rl-extra-item {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  white-space: nowrap;
}
.rl-note {
  font-size: var(--g-fs-sm);
  line-height: 1.5;
}
.rl-warn {
  color: var(--el-color-warning);
}
.rl-note.is-error {
  color: var(--el-color-danger);
}
.rl-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  align-items: center;
}
.w-90 {
  width: 90px;
}
.w-100 {
  width: 100px;
}
.w-110 {
  width: 110px;
}
.w-160 {
  width: 160px;
}
@media (max-width: 767.98px) {
  .rl-scope,
  .rl-keyname {
    flex: 1 1 140px;
    width: auto;
  }
  .rl-more-text {
    display: none;
  }
}
</style>
