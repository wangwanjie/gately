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
          default-first-option
          fit-input-width
          :filter-method="(q: string) => (countryQuery = q)"
          :reserve-keyword="false"
          :placeholder="t('siteAccess.countrySelectPlaceholder')"
          class="w-full"
          data-test="country-select"
        >
          <template #label="{ value }">{{ countryLabel(String(value), locale) }}</template>
          <el-option v-for="o in countryOpts" :key="o.value" :label="o.label" :value="o.value" />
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
          default-first-option
          fit-input-width
          :reserve-keyword="false"
          :placeholder="t('siteAccess.asnSelectPlaceholder')"
          class="w-full"
          data-test="asn-select"
        >
          <template #label="{ value }">{{ asnText(String(value), asnOrgs) }}</template>
          <el-option v-for="a in asnOpts" :key="a.value" :label="a.label" :value="a.value" />
        </el-select>
        <div class="form-help">
          {{ t('siteAccess.lanAlwaysAllowed') }}
          <span v-if="asnLoaded">{{ t('siteAccess.asnLoaded') }}</span>
          <span v-else-if="asnChecked" class="warn">{{ t('siteAccess.asnMissing') }}</span>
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
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, Plus, Trash2 } from 'lucide-vue-next'
import { api } from '../api'
import { copyText } from '../composables/useClipboard'
import { splitCommasOrSpaces } from '../composables/useListText'
import { firstHost } from '../siteUrl'
import { asnOptions, asnText, COMMON_ASN_PRESETS, COUNTRY_QUICK_GROUPS, countryLabel, countryOptions, parseASNList, parseCountryList, type ASNItem } from '../geoPresets'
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
const asnLoaded = ref(false)
// asnChecked 为是否已查到数据库状态，查到前不提示「尚未导入」
const asnChecked = ref(false)
// asnQuery 为 ASN 多选框的关键词，asnFound 为它在已导入数据库中的检索结果，asnOrgs 为已查到的组织名（按编号索引）
const asnQuery = ref('')
const asnFound = ref<ASNItem[]>([])
const asnOrgs = ref<Record<string, string>>({})
let asnSearchTimer: ReturnType<typeof setTimeout> | undefined
// asnSearchSeq 用于丢弃过期的检索结果：输入变化后，先发出的请求可能后返回
let asnSearchSeq = 0

// 一个选项可能是「CN,HK」这样的合并选项，写回时拆开并去重
const selectedCountries = computed({
  get: () => (site.value.countries ?? []).map((c) => c.trim().toUpperCase()).filter(Boolean),
  set: (vals: string[]) => {
    site.value.countries = [...new Set(vals.flatMap((v) => parseCountryList(v) ?? []))]
  },
})
const countryQuery = ref('')
const countryOpts = computed(() => countryOptions(countryQuery.value, selectedCountries.value, locale.value))

function applyCountryGroup(codes: string[]) {
  selectedCountries.value = [...selectedCountries.value, ...codes]
}

const selectedASNs = computed({
  get: () => (site.value.asns ?? []).map((n) => String(n)),
  set: (vals: string[]) => {
    site.value.asns = [...new Set(vals.flatMap((v) => parseASNList(v) ?? []))]
  },
})
const asnOpts = computed(() => asnOptions(asnQuery.value, asnFound.value, selectedASNs.value, asnOrgs.value))

interface ASNSearchResp {
  loaded: boolean
  total: number
  items: ASNItem[]
}

function rememberOrgs(items: ASNItem[]) {
  asnOrgs.value = { ...asnOrgs.value, ...Object.fromEntries(items.filter((it) => it.org).map((it) => [String(it.number), it.org])) }
}

// resolveASNs 查询还不知道组织名的编号（一次最多 200 个，与接口上限一致），失败时只显示编号
async function resolveASNs(ids: string[]) {
  const missing = ids.filter((id) => !asnOrgs.value[id]).slice(0, 200)
  if (!asnLoaded.value || missing.length === 0) {
    return
  }
  try {
    rememberOrgs((await api.get<ASNSearchResp>(`/api/webservice/geoip/asn/search?ids=${missing.join(',')}`)).items)
  } catch {
    // 组织名只用于展示
  }
}

// searchASNs 先按输入立即给出本地匹配的选项，再用数据库检索结果补充
function searchASNs(query: string) {
  clearTimeout(asnSearchTimer)
  const seq = ++asnSearchSeq
  const q = query.trim()
  asnQuery.value = q
  asnFound.value = []
  if (!asnLoaded.value || !q) {
    return
  }
  asnSearchTimer = setTimeout(async () => {
    try {
      const { items } = await api.get<ASNSearchResp>(`/api/webservice/geoip/asn/search?q=${encodeURIComponent(q)}&limit=50`)
      if (seq === asnSearchSeq) {
        asnFound.value = items
        rememberOrgs(items)
      }
    } catch {
      // 检索失败时仍可输入编号
    }
  }, 150)
}

onBeforeUnmount(() => clearTimeout(asnSearchTimer))

// 只在启用 ASN 过滤时查询组织名：后端首次检索要为整个数据库建索引，没用到时不触发
watch([selectedASNs, () => site.value.asnMode, asnLoaded], ([ids, mode, loaded]) => {
  if (mode && loaded) {
    void resolveASNs([...ids, ...COMMON_ASN_PRESETS.map((p) => String(p.number))])
  }
})

onMounted(async () => {
  try {
    geoLoaded.value = (await api.get<{ loaded: boolean }>('/api/webservice/geoip')).loaded
  } catch {
    geoLoaded.value = false
  }
  try {
    asnLoaded.value = (await api.get<{ loaded: boolean }>('/api/webservice/geoip/asn')).loaded
  } catch {
    asnLoaded.value = false
  }
  asnChecked.value = true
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
