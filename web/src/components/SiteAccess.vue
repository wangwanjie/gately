<template>
  <div>
    <el-form-item v-if="site.webAuth || site.basicAuth" :label="t('siteAccess.authScope')">
      <el-checkbox v-model="site.authOptional">{{ t('siteAccess.authOptional') }}</el-checkbox>
    </el-form-item>

    <el-form-item :label="t('siteAccess.pathRules')">
      <div class="rows">
        <div v-for="(r, i) in site.rules" :key="i" class="row">
          <el-input v-model="r.prefix" placeholder="/admin" class="w-prefix mono" />
          <el-select v-model="r.auth" class="w-auth" :empty-values="[null, undefined]">
            <el-option :label="t('siteAccess.authInherit')" value="" />
            <el-option :label="t('siteAccess.authOff')" value="off" />
            <el-option :label="t('siteAccess.authOn')" value="on" />
          </el-select>
          <el-select v-model="r.ipMode" class="w-ip" :empty-values="[null, undefined]">
            <el-option :label="t('siteAccess.ipInherit')" value="" />
            <el-option :label="t('siteAccess.ipWhitelist')" value="whitelist" />
            <el-option :label="t('siteAccess.ipBlacklist')" value="blacklist" />
          </el-select>
          <ListInput v-if="r.ipMode" v-model="r.ipList" :split="splitCommasOrSpaces" separator=", " placeholder="192.168.1.0/24, 10.0.0.1" class="mono flex" />
          <el-select v-if="r.ipMode && ipLists.length" v-model="r.ipSets" multiple collapse-tags :placeholder="t('siteAccess.ipSetsPlaceholder')" class="w-sets">
            <el-option v-for="o in ipLists" :key="o.key" :label="o.name" :value="o.key" />
          </el-select>
          <el-button text type="danger" :icon="Trash2" @click="site.rules.splice(i, 1)" />
        </div>
        <el-button text :icon="Plus" @click="site.rules.push({ prefix: '/', auth: '', ipMode: '', ipList: [], ipSets: [] })">{{ t('siteAccess.addRule') }}</el-button>
        <div class="form-help">{{ t('siteAccess.rulesHelp') }}</div>
      </div>
    </el-form-item>

    <el-form-item :label="t('siteAccess.countryFilter')">
      <el-radio-group v-model="site.countryMode">
        <el-radio-button value="">{{ t('siteAccess.countryOff') }}</el-radio-button>
        <el-radio-button value="allow">{{ t('siteAccess.countryAllow') }}</el-radio-button>
        <el-radio-button value="deny">{{ t('siteAccess.countryDeny') }}</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item v-if="site.countryMode" :label="t('siteAccess.countryCodes')">
      <div class="rows">
        <el-select
          v-model="selectedCountries"
          multiple
          filterable
          allow-create
          default-first-option
          :reserve-keyword="false"
          :placeholder="t('siteAccess.countrySelectPlaceholder')"
          class="w-full"
          data-test="country-select"
        >
          <el-option v-for="code in countryOptions" :key="code" :label="countryLabel(code, locale)" :value="code" />
        </el-select>
        <div class="preset-row">
          <el-button v-for="g in COUNTRY_QUICK_GROUPS" :key="g.id" size="small" plain @click="applyCountryGroup(g.codes)">
            {{ t(`siteAccess.countryGroup.${g.id}`) }}
          </el-button>
          <el-button v-if="selectedCountries.length" size="small" text @click="selectedCountries = []">{{ t('siteAccess.clearAll') }}</el-button>
        </div>
        <div class="form-help">
          {{ t('siteAccess.lanAlwaysAllowed') }}
          <span v-if="geoLoaded">{{ t('siteAccess.geoLoaded') }}</span>
          <span v-else class="warn">{{ t('siteAccess.geoMissing') }}</span>
        </div>
      </div>
    </el-form-item>

    <el-form-item :label="t('siteAccess.asnFilter')">
      <el-radio-group v-model="site.asnMode" data-test="asn-mode">
        <el-radio-button value="">{{ t('siteAccess.countryOff') }}</el-radio-button>
        <el-radio-button value="allow">{{ t('siteAccess.countryAllow') }}</el-radio-button>
        <el-radio-button value="deny">{{ t('siteAccess.countryDeny') }}</el-radio-button>
      </el-radio-group>
    </el-form-item>
    <el-form-item v-if="site.asnMode" :label="t('siteAccess.asnList')">
      <div class="rows">
        <el-select
          v-model="selectedASNs"
          multiple
          filterable
          remote
          :remote-method="searchASNs"
          :loading="asnSearching"
          allow-create
          default-first-option
          :reserve-keyword="false"
          :placeholder="t('siteAccess.asnSelectPlaceholder')"
          class="w-full"
          data-test="asn-select"
        >
          <el-option v-for="a in asnOptions" :key="a.value" :label="a.label" :value="a.value" />
        </el-select>
        <div class="form-help">
          {{ t('siteAccess.lanAlwaysAllowed') }}
          <span v-if="asnLoaded">{{ t('siteAccess.asnLoaded') }}</span>
          <span v-else class="warn">{{ t('siteAccess.asnMissing') }}</span>
        </div>
      </div>
    </el-form-item>

    <el-form-item v-if="site.webAuth || site.basicAuth" :label="t('siteAccess.shareLinks')">
      <div class="rows">
        <div v-for="(l, i) in site.shareLinks" :key="l.key ?? i" class="row">
          <el-input v-model="l.name" :placeholder="t('siteAccess.shareNamePlaceholder')" class="w-name" />
          <el-date-picker v-model="l.expiresAt" type="datetime" :placeholder="t('siteAccess.noExpiry')" value-format="YYYY-MM-DDTHH:mm:ssZ" class="w-date" />
          <el-input-number v-model="l.maxUses" :min="0" controls-position="right" class="w-uses" />
          <el-input v-model="l.pathPrefix" :placeholder="t('siteAccess.pathLimitPlaceholder')" class="mono w-path" />
          <el-button text :icon="Copy" :disabled="!l.token" :title="l.token ? t('siteAccess.copyLink') : t('siteAccess.copyAfterSave')" @click="copyLink(l)" />
          <el-button text type="danger" :icon="Trash2" @click="site.shareLinks.splice(i, 1)" />
        </div>
        <el-button text :icon="Plus" @click="addLink">{{ t('siteAccess.addShareLink') }}</el-button>
        <div class="form-help">{{ t('siteAccess.shareHelp') }}</div>
      </div>
    </el-form-item>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, Plus, Trash2 } from 'lucide-vue-next'
import { api } from '../api'
import { copyText } from '../composables/useClipboard'
import { splitCommasOrSpaces } from '../composables/useListText'
import { firstHost } from '../siteUrl'
import { COMMON_ASN_PRESETS, COMMON_COUNTRY_CODES, COUNTRY_QUICK_GROUPS, countryLabel, parseASNToken } from '../geoPresets'
import ListInput from './ListInput.vue'

export interface PathRule {
  prefix: string
  auth: string
  ipMode: string
  ipList: string[]
  // ipSets 为引用的订阅 IP 列表 key
  ipSets?: string[]
}

export interface ShareLink {
  key?: string
  name: string
  token: string
  expiresAt?: string
  maxUses: number
  pathPrefix: string
}

export interface AccessFields {
  webAuth: boolean
  basicAuth: boolean
  domains: string[] | null
  authOptional: boolean
  countryMode: string
  countries: string[] | null
  asnMode?: string
  asns?: number[] | null
  rules: PathRule[]
  shareLinks: ShareLink[]
}

const { t, locale } = useI18n()
const props = withDefaults(defineProps<{ tls: boolean; port: number; ipLists?: { key: string; name: string }[] }>(), { ipLists: () => [] })
const site = defineModel<AccessFields>('site', { required: true })
const geoLoaded = ref(true)
const asnLoaded = ref(true)
const asnSearching = ref(false)
// 从已加载的 asn.mmdb 实时检索结果与已选编号的组织名缓存
const asnRemoteItems = ref<{ number: number; org: string }[]>([])
const asnResolvedMap = ref<Record<string, string>>({})
let asnSearchTimer: ReturnType<typeof setTimeout> | undefined

const selectedCountries = computed({
  get: () => (site.value.countries ?? []).map((c) => c.trim().toUpperCase()).filter(Boolean),
  set: (vals: string[]) => {
    const out: string[] = []
    for (const v of vals) {
      const code = v.trim().toUpperCase()
      if (code && !out.includes(code)) {
        out.push(code)
      }
    }
    site.value.countries = out
  },
})

const countryOptions = computed(() => {
  const seen = new Set<string>(COMMON_COUNTRY_CODES)
  for (const c of selectedCountries.value) {
    seen.add(c)
  }
  return [...seen]
})

function applyCountryGroup(codes: string[]) {
  const next = new Set(selectedCountries.value)
  for (const c of codes) {
    next.add(c)
  }
  selectedCountries.value = [...next]
}

const selectedASNs = computed({
  get: () => (site.value.asns ?? []).map((n) => String(n)),
  set: (vals: string[]) => {
    const out: number[] = []
    for (const v of vals) {
      const n = parseASNToken(v)
      if (n !== null && !out.includes(n)) {
        out.push(n)
      }
    }
    site.value.asns = out
  },
})

const asnOptions = computed(() => {
  const map = new Map<string, string>()
  // 有远端全库搜索结果时优先展示；否则用常用预设兜底
  if (asnRemoteItems.value.length > 0) {
    for (const p of asnRemoteItems.value) {
      map.set(String(p.number), p.org ? `AS${p.number} · ${p.org}` : `AS${p.number}`)
    }
  } else {
    for (const p of COMMON_ASN_PRESETS) {
      const org = asnResolvedMap.value[String(p.number)] || p.org
      map.set(String(p.number), `AS${p.number} · ${org}`)
    }
  }
  for (const s of selectedASNs.value) {
    if (!map.has(s)) {
      const org = asnResolvedMap.value[s]
      map.set(s, org ? `AS${s} · ${org}` : `AS${s}`)
    }
  }
  return [...map.entries()].map(([value, label]) => ({ value, label }))
})

interface ASNSearchResp {
  loaded: boolean
  total: number
  items: { number: number; org: string }[]
}

async function resolveSelectedASNs(ids: string[]) {
  if (!asnLoaded.value || ids.length === 0) {
    return
  }
  const missing = ids.filter((id) => !asnResolvedMap.value[id])
  if (missing.length === 0) {
    return
  }
  try {
    const res = await api.get<ASNSearchResp>(`/api/webservice/geoip/asn/search?ids=${encodeURIComponent(missing.join(','))}`)
    if (res.loaded && res.items?.length) {
      const next = { ...asnResolvedMap.value }
      for (const it of res.items) {
        if (it.org) {
          next[String(it.number)] = it.org
        }
      }
      asnResolvedMap.value = next
    }
  } catch {
    // 忽略回显解析失败，保留 AS 编号
  }
}

function searchASNs(query: string) {
  if (asnSearchTimer) {
    clearTimeout(asnSearchTimer)
  }
  const q = query.trim()
  if (!asnLoaded.value || !q) {
    asnRemoteItems.value = []
    return
  }
  asnSearchTimer = setTimeout(async () => {
    asnSearching.value = true
    try {
      const res = await api.get<ASNSearchResp>(`/api/webservice/geoip/asn/search?q=${encodeURIComponent(q)}&limit=50`)
      asnRemoteItems.value = res.items ?? []
      if (res.items?.length) {
        const next = { ...asnResolvedMap.value }
        for (const it of res.items) {
          if (it.org) {
            next[String(it.number)] = it.org
          }
        }
        asnResolvedMap.value = next
      }
    } catch {
      asnRemoteItems.value = []
    } finally {
      asnSearching.value = false
    }
  }, 150)
}

watch(selectedASNs, (ids) => {
  void resolveSelectedASNs(ids)
})

onMounted(async () => {
  try {
    geoLoaded.value = (await api.get<{ loaded: boolean }>('/api/webservice/geoip')).loaded
  } catch {
    geoLoaded.value = false
  }
  try {
    asnLoaded.value = (await api.get<{ loaded: boolean }>('/api/webservice/geoip/asn')).loaded
    if (asnLoaded.value) {
      const seed = [...new Set([...selectedASNs.value, ...COMMON_ASN_PRESETS.map((p) => String(p.number))])]
      await resolveSelectedASNs(seed)
    }
  } catch {
    asnLoaded.value = false
  }
})

function addLink() {
  site.value.shareLinks.push({ name: '', token: '', maxUses: 0, pathPrefix: '' })
}

// copyLink 用站点的首个具体域名与监听端口拼出分享地址；通配域名（含首段通配 api-*.example.com）不能直接访问，
// 全是通配时退回当前页面的主机名
function copyLink(l: ShareLink) {
  const host = firstHost(site.value.domains) ?? location.hostname
  const defaultPort = props.tls ? 443 : 80
  const port = props.port === defaultPort ? '' : `:${props.port}`
  copyText(`${props.tls ? 'https' : 'http'}://${host}${port}/?_gs=${l.token}`)
}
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
  gap: var(--g-space-2);
  align-items: center;
  flex-wrap: wrap;
}
.flex {
  flex: 1;
  min-width: 140px;
}
.w-prefix {
  width: 130px;
}
.w-auth,
.w-ip {
  width: 140px;
}
.w-sets {
  width: 180px;
}
.w-name {
  width: 130px;
}
.w-date {
  width: 180px;
}
.w-uses {
  width: 100px;
}
.w-path {
  width: 140px;
}
.warn {
  color: var(--el-color-warning);
}
.preset-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  align-items: center;
}
.w-full {
  width: 100%;
}
</style>
