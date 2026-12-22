<template>
  <!-- 设置 › 常规：DNS、出站限制、时区、语言、存储占用、运行参数、重启 -->
  <div>
    <div v-if="form" id="sec-network" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Globe :size="16" />{{ t('settings.network.title') }}</div>
      </div>
      <div class="g-card-body">
        <el-form :model="form" label-width="140px" :label-position="labelPosition">
          <el-form-item id="sec-dns" :label="t('settings.network.dnsServers')">
            <el-select
              v-model="dnsServers"
              multiple
              filterable
              allow-create
              default-first-option
              :reserve-keyword="false"
              :placeholder="t('settings.network.dnsPlaceholder')"
              class="w-480"
            >
              <el-option v-for="d in dnsPresets" :key="d.value" :label="`${d.value}（${d.label}）`" :value="d.value" />
            </el-select>
            <div class="form-help">{{ t('settings.network.dnsHelp') }}</div>
          </el-form-item>
          <el-form-item id="sec-outbound" :label="t('settings.network.restrictOutbound')">
            <el-switch v-model="form.restrictOutbound" />
            <span class="help">{{ t('settings.network.restrictOutboundSwitch') }}</span>
            <div class="form-help">{{ t('settings.network.restrictOutboundHelp') }}</div>
          </el-form-item>
          <el-form-item id="sec-timezone" :label="t('settings.network.timeZone')">
            <el-select v-model="form.timeZone" filterable allow-create default-first-option clearable value-on-clear="" :placeholder="t('settings.network.timeZonePlaceholder')" class="w-280">
              <el-option v-for="z in timeZones" :key="z.value" :label="`${z.label}  ${z.value}`" :value="z.value" />
            </el-select>
            <div class="form-help">{{ t('settings.network.timeZoneHelp', { zone: info?.timeZone || '-' }) }}</div>
          </el-form-item>
          <el-form-item id="sec-language" :label="t('settings.network.serverLanguage')">
            <el-select v-model="form.language" class="w-280" :empty-values="[null, undefined]">
              <el-option value="" :label="t('settings.network.serverLanguageAuto')" />
              <el-option v-for="l in locales" :key="l.code" :value="l.code" :label="l.name" />
            </el-select>
            <div class="form-help">{{ t('settings.network.serverLanguageHelp') }}</div>
          </el-form-item>
        </el-form>
      </div>
    </div>
    <div id="sec-storage">
      <StorageUsageCard :active="active" />
    </div>
    <div v-if="form" id="sec-runtime" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Gauge :size="16" />{{ t('settings.runtime.title') }}</div>
      </div>
      <div class="g-card-body">
        <el-form :model="form" label-width="140px" :label-position="labelPosition">
          <el-form-item :label="t('settings.runtime.gcPercent')">
            <el-input-number v-model="form.gcPercent" :min="0" :max="1000" :step="10" />
            <span class="help">{{ t('settings.runtime.gcPercentHelp') }}</span>
          </el-form-item>
          <el-form-item :label="t('settings.runtime.maxProcs')">
            <el-input-number v-model="form.maxProcs" :min="0" :max="1024" />
            <span class="help">{{ t('settings.runtime.maxProcsHelp', { count: info?.numCPU ?? '-' }) }}</span>
          </el-form-item>
        </el-form>
      </div>
    </div>
    <div id="sec-restart" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><RotateCw :size="16" />{{ t('settings.restart.title') }}</div>
      </div>
      <div class="g-card-body restart-row">
        <span class="muted">{{ t('settings.restart.desc') }}</span>
        <el-button type="warning" plain :icon="RotateCw" @click="emit('restart')">{{ t('settings.restart.button') }}</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Gauge, Globe, RotateCw } from 'lucide-vue-next'
import StorageUsageCard from '../../components/StorageUsageCard.vue'
import { useFormLayout } from '../../composables/useIsMobile'
import { locales } from '../../i18n/locales'
import { useSettingsStore } from './settingsStore'

// active：本页签是否可见，存储占用卡片只在可见时统计
defineProps<{ active: boolean }>()
const emit = defineEmits<{ restart: [] }>()
const { t } = useI18n()
const { labelPosition } = useFormLayout()
const { form, info } = useSettingsStore()

const dnsServers = computed({
  get: () => form.value?.dnsServers ?? [],
  set: (v: string[]) => {
    if (form.value) {
      form.value.dnsServers = v.map((s) => s.trim()).filter(Boolean)
    }
  },
})

// 预设项的显示名依赖当前语言，用 computed 保证切换语言后刷新
const dnsPresets = computed(() => [
  { value: '223.5.5.5', label: t('settings.network.dns.ali') },
  { value: '119.29.29.29', label: t('settings.network.dns.tencent') },
  { value: '180.76.76.76', label: t('settings.network.dns.baidu') },
  { value: '114.114.114.114', label: t('settings.network.dns.114') },
  { value: '1.1.1.1', label: t('settings.network.dns.cloudflare') },
  { value: '8.8.8.8', label: t('settings.network.dns.google') },
  { value: '9.9.9.9', label: t('settings.network.dns.quad9') },
])

const timeZones = computed(() => [
  { value: 'Asia/Shanghai', label: t('settings.network.zones.china') },
  { value: 'Asia/Hong_Kong', label: t('settings.network.zones.hongKong') },
  { value: 'Asia/Taipei', label: t('settings.network.zones.taipei') },
  { value: 'Asia/Tokyo', label: t('settings.network.zones.tokyo') },
  { value: 'Asia/Seoul', label: t('settings.network.zones.seoul') },
  { value: 'Asia/Singapore', label: t('settings.network.zones.singapore') },
  { value: 'Europe/London', label: t('settings.network.zones.london') },
  { value: 'Europe/Berlin', label: t('settings.network.zones.berlin') },
  { value: 'Europe/Moscow', label: t('settings.network.zones.moscow') },
  { value: 'America/New_York', label: t('settings.network.zones.newYork') },
  { value: 'America/Chicago', label: t('settings.network.zones.chicago') },
  { value: 'America/Los_Angeles', label: t('settings.network.zones.losAngeles') },
  { value: 'Australia/Sydney', label: t('settings.network.zones.sydney') },
  { value: 'UTC', label: t('settings.network.zones.utc') },
])
</script>

<style scoped>
.restart-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--g-space-5);
  font-size: var(--g-fs-md);
}
</style>
