<template>
  <div>
    <el-divider content-position="left">{{ t('accessSettings.autoBan') }}</el-divider>
    <el-form-item :label="t('accessSettings.authFailBan')">
      <el-input-number v-model="minutes" :min="0" :max="43200" />
      <span class="inline-help">{{ t('accessSettings.authFailBanHelp') }}</span>
    </el-form-item>
    <el-form-item :label="t('accessSettings.banList')">
      <!-- 入侵防护开启时，封禁统一在该模块中管理（与端口转发等服务共用同一张封禁表） -->
      <div v-if="guardOn" class="rows">
        <div class="meta">{{ t('accessSettings.guardManaged', { count: bans.length }) }}</div>
        <div><router-link to="/guard" class="link">{{ t('accessSettings.openGuard') }}</router-link></div>
      </div>
      <div v-else ref="banRows" class="rows">
        <EmptyState v-if="!bans.length" :description="t('accessSettings.noBans')" size="sm" />
        <!-- 只渲染当前页，被扫描时封禁可能积累到数千条 -->
        <div v-for="b in banPager.rows.value" :key="b.key" class="row">
          <span class="mono key">{{ b.key }}</span>
          <IpGeo :ip="b.key" />
          <el-tag size="small" :type="b.manual ? 'info' : 'warning'">{{ b.reason }}</el-tag>
          <span class="meta">{{ b.permanent ? t('accessSettings.permanent') : t('accessSettings.until', { time: new Date(b.until).toLocaleString() }) }}</span>
          <el-button text size="small" @click="unban(b.key)">{{ t('accessSettings.unban') }}</el-button>
        </div>
        <ListPager :pager="banPager" :anchor="banRows" compact class="pager" />
        <div class="row">
          <el-input v-model="newIp" :placeholder="t('accessSettings.manualBanIp')" class="mono ip" />
          <!-- 勾选永久时不限时长（接口 seconds 为 -1） -->
          <el-input-number v-model="newHours" :min="1" :max="720" :disabled="newPermanent" />
          <span class="meta">{{ t('accessSettings.hours') }}</span>
          <el-checkbox v-model="newPermanent">{{ t('accessSettings.permanent') }}</el-checkbox>
          <el-button size="small" :disabled="!newIp" @click="addBan">{{ t('accessSettings.ban') }}</el-button>
        </div>
      </div>
    </el-form-item>

    <el-divider content-position="left">{{ t('accessSettings.geoTitle') }}</el-divider>
    <el-form-item :label="t('common.status')">
      <div class="rows">
        <div v-if="geo.loaded">
          {{ t('accessSettings.geoLoaded', { type: geo.type, buildTime: geo.buildTime ? new Date(geo.buildTime).toLocaleDateString() : '-', size: (geo.size / 1024 / 1024).toFixed(1) }) }}
          <el-button text size="small" type="danger" @click="removeGeo">{{ t('accessSettings.remove') }}</el-button>
        </div>
        <div v-else class="meta">{{ t('accessSettings.geoNotImported') }}</div>
        <div v-if="geo.loaded && !geo.city" class="meta">{{ t('accessSettings.geoCountryOnly') }}</div>
        <div class="row">
          <el-upload :show-file-list="false" :http-request="upload" accept=".mmdb,.gz,.tgz">
            <el-button size="small" :icon="Upload" :loading="busy">{{ t('accessSettings.uploadMmdb') }}</el-button>
          </el-upload>
        </div>
        <div class="row">
          <el-input v-model="geoUrl" :placeholder="t('accessSettings.mmdbUrlPlaceholder')" class="mono flex" />
          <el-button size="small" :loading="busy" :disabled="!geoUrl" @click="download">{{ t('common.download') }}</el-button>
        </div>
        <!-- 下载地址常在 GitHub 上，可以经代理下载；只用于本次下载，不保存 -->
        <div class="row">
          <span class="meta">{{ t('accessSettings.geoProxy') }}</span>
          <ProxyInput v-model="geoProxy" class="flex" />
        </div>
      </div>
    </el-form-item>
    <el-form-item :label="t('accessSettings.asnDbLabel')">
      <div class="rows">
        <div v-if="asnGeo.loaded">
          {{ t('accessSettings.geoLoaded', { type: asnGeo.type, buildTime: asnGeo.buildTime ? new Date(asnGeo.buildTime).toLocaleDateString() : '-', size: (asnGeo.size / 1024 / 1024).toFixed(1) }) }}
          <el-button text size="small" type="danger" @click="removeAsnGeo">{{ t('accessSettings.remove') }}</el-button>
        </div>
        <div v-else class="meta">{{ t('accessSettings.asnNotImported') }}</div>
        <div class="row">
          <el-upload :show-file-list="false" :http-request="uploadAsn" accept=".mmdb,.gz,.tgz">
            <el-button size="small" :icon="Upload" :loading="asnBusy">{{ t('accessSettings.uploadMmdb') }}</el-button>
          </el-upload>
        </div>
        <div class="row">
          <el-input v-model="asnGeoUrl" :placeholder="t('accessSettings.asnUrlPlaceholder')" class="mono flex" />
          <el-button size="small" :loading="asnBusy" :disabled="!asnGeoUrl" @click="downloadAsn">{{ t('common.download') }}</el-button>
        </div>
      </div>
    </el-form-item>
    <el-form-item :label="t('accessSettings.ipGeo')">
      <div class="rows">
        <el-switch v-model="ipGeoEnabled" />
        <div class="form-help block">{{ t('accessSettings.ipGeoHelp') }}</div>
      </div>
    </el-form-item>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Upload } from 'lucide-vue-next'
import { api } from '../api'
import { moduleEnabled } from '../nav'
import ProxyInput from './ProxyInput.vue'
import ListPager from './ListPager.vue'
import IpGeo from './IpGeo.vue'
import { ipGeoEnabled, resetIpGeo } from '../composables/useIpGeo'
import { usePager } from '../composables/usePager'
import EmptyState from './EmptyState.vue'

interface Ban {
  key: string
  until: string
  permanent?: boolean
  reason: string
  manual: boolean
}
interface GeoInfo {
  loaded: boolean
  type?: string
  buildTime?: string
  size: number
  // city 为城市库，可显示到省和城市
  city?: boolean
}

const { t } = useI18n()
const seconds = defineModel<number>('autoBanSeconds', { required: true })
const minutes = computed({ get: () => Math.round((seconds.value ?? 0) / 60), set: (v: number) => (seconds.value = (v ?? 0) * 60) })
const bans = ref<Ban[]>([])
const banPager = usePager(() => bans.value, { storageKey: 'access.bans', defaultSize: 20 })
const banRows = ref<HTMLElement | null>(null)
const guardOn = computed(() => moduleEnabled('guard'))
const geo = ref<GeoInfo>({ loaded: false, size: 0 })
const asnGeo = ref<GeoInfo>({ loaded: false, size: 0 })
const newIp = ref('')
const newHours = ref(24)
const newPermanent = ref(false)
const geoUrl = ref('')
const asnGeoUrl = ref('')
// geoProxy 为下载数据库使用的代理，默认复用全局更新代理（未设置更新代理时等同直连）
const geoProxy = ref('update')
const busy = ref(false)
const asnBusy = ref(false)

async function loadBans() {
  bans.value = await api.get<Ban[]>('/api/webservice/bans')
}

async function loadGeo() {
  geo.value = await api.get<GeoInfo>('/api/webservice/geoip')
}

async function loadAsnGeo() {
  asnGeo.value = await api.get<GeoInfo>('/api/webservice/geoip/asn')
}

async function addBan() {
  try {
    await api.post('/api/webservice/bans', { key: newIp.value, seconds: newPermanent.value ? -1 : newHours.value * 3600 })
    newIp.value = ''
    newPermanent.value = false
    await loadBans()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function unban(key: string) {
  try {
    await api.del('/api/webservice/bans', { key })
    await loadBans()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function upload(opt: { file: File }) {
  busy.value = true
  try {
    const fd = new FormData()
    fd.append('file', opt.file, opt.file.name)
    geo.value = await api.post<GeoInfo>('/api/webservice/geoip/upload', fd)
    resetIpGeo()
    ElMessage.success(t('accessSettings.geoImported'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

async function download() {
  busy.value = true
  try {
    geo.value = await api.post<GeoInfo>('/api/webservice/geoip/download', { url: geoUrl.value, proxy: geoProxy.value.trim() })
    resetIpGeo()
    ElMessage.success(t('accessSettings.geoDownloaded'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

async function removeGeo() {
  try {
    geo.value = await api.del<GeoInfo>('/api/webservice/geoip')
    resetIpGeo()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function uploadAsn(opt: { file: File }) {
  asnBusy.value = true
  try {
    const fd = new FormData()
    fd.append('file', opt.file, opt.file.name)
    asnGeo.value = await api.post<GeoInfo>('/api/webservice/geoip/asn/upload', fd)
    resetIpGeo()
    ElMessage.success(t('accessSettings.asnImported'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    asnBusy.value = false
  }
}

async function downloadAsn() {
  asnBusy.value = true
  try {
    asnGeo.value = await api.post<GeoInfo>('/api/webservice/geoip/asn/download', { url: asnGeoUrl.value, proxy: geoProxy.value.trim() })
    resetIpGeo()
    ElMessage.success(t('accessSettings.asnDownloaded'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    asnBusy.value = false
  }
}

async function removeAsnGeo() {
  try {
    asnGeo.value = await api.del<GeoInfo>('/api/webservice/geoip/asn')
    resetIpGeo()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(() => {
  Promise.all([loadBans(), loadGeo(), loadAsnGeo()]).catch((e) => ElMessage.error((e as Error).message))
})
</script>

<style scoped>
.rows {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
}
.row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  align-items: center;
}
.key {
  min-width: 150px;
}
.pager {
  margin-top: 0;
  align-items: flex-start;
}
.ip {
  width: 200px;
}
.flex {
  flex: 1;
}
.link {
  color: var(--g-text-primary);
  font-size: var(--g-fs-md);
}
.meta,
.inline-help {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.inline-help {
  margin-left: var(--g-space-4);
}
</style>
