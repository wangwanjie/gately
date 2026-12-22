<template>
  <div>
    <el-form-item :label="t('ipSourceEditor.fetchIp', { family })">
      <el-switch v-model="model.enable" />
    </el-form-item>
    <template v-if="model.enable">
      <el-form-item :label="t('ipSourceEditor.method')">
        <el-radio-group v-model="model.type">
          <el-radio-button value="url">{{ t('ipSourceEditor.typeUrl') }}</el-radio-button>
          <el-radio-button value="netInterface">{{ t('ipSourceEditor.typeInterface') }}</el-radio-button>
          <el-radio-button value="command">{{ t('ipSourceEditor.typeCommand') }}</el-radio-button>
          <!-- DHCPv6 租约只提供 IPv6 地址 -->
          <el-radio-button v-if="family === 6" value="dhcpLease">{{ t('ipSourceEditor.typeDhcpLease') }}</el-radio-button>
        </el-radio-group>
      </el-form-item>
      <el-form-item v-if="model.type === 'url'" :label="t('ipSourceEditor.urls')">
        <el-input v-model="urlsText" type="textarea" :rows="4" :placeholder="t('ipSourceEditor.urlsPlaceholder')" class="mono" />
      </el-form-item>
      <el-form-item v-if="model.type === 'netInterface'" :label="t('ipSourceEditor.interface')">
        <el-select v-model="model.interface" filterable allow-create style="width: 100%" :placeholder="t('ipSourceEditor.interfacePlaceholder')">
          <el-option v-for="i in interfaces" :key="i.name" :label="i.name" :value="i.name">
            <span>{{ i.name }}</span>
            <span class="iface-addrs">{{ i.addrs.join('  ') }}</span>
          </el-option>
        </el-select>
      </el-form-item>
      <el-form-item v-if="model.type === 'command'" :label="t('ipSourceEditor.command')">
        <el-input v-model="model.command" :placeholder="t('ipSourceEditor.commandPlaceholder')" class="mono" />
      </el-form-item>
      <el-form-item v-if="model.type === 'dhcpLease'" :label="t('ipSourceEditor.device')">
        <div class="lease-row">
          <!-- 可从租约列表选择，也可直接填写 DUID（设备暂时离线、租约已过期时） -->
          <el-select
            v-model="model.duid"
            filterable
            allow-create
            default-first-option
            clearable
            class="lease-select"
            popper-class="dhcp-lease-popper"
            :loading="leasesLoading"
            :placeholder="t('ipSourceEditor.devicePlaceholder')"
          >
            <el-option v-for="d in leases" :key="d.duid" :label="deviceLabel(d)" :value="d.duid">
              <div class="lease-opt">
                <div class="lease-line">
                  <span class="lease-host" :class="{ dim: !d.hostname }">{{ d.hostname || t('ipSourceEditor.noHostname') }}</span>
                  <span class="lease-addr mono">{{ d.address || d.addrs[0] || '' }}</span>
                </div>
                <div class="lease-duid mono">{{ d.duid }}</div>
              </div>
            </el-option>
          </el-select>
          <el-button :loading="leasesLoading" @click="loadLeases">{{ t('common.refresh') }}</el-button>
        </div>
        <div class="lease-hint" :class="{ err: !!leasesError }">
          {{ leasesError || (leasesLoaded && leases.length === 0 ? t('ipSourceEditor.noLeases') : t('ipSourceEditor.dhcpLeaseHint')) }}
        </div>
      </el-form-item>
      <el-form-item :label="t('ipSourceEditor.regex')">
        <el-input v-model="model.regex" :placeholder="t('ipSourceEditor.regexPlaceholder')" class="mono" />
      </el-form-item>
      <el-form-item>
        <el-button v-if="moduleBuilt('ddns')" size="small" :loading="testing" @click="test">{{ t('ipSourceEditor.testFetch') }}</el-button>
        <span v-if="result" class="result" :class="{ err: resultError }">{{ result }}</span>
      </el-form-item>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { moduleBuilt } from '../nav'
import { useListText, splitLines } from '../composables/useListText'

export interface IPSource {
  enable: boolean
  type: string
  urls: string[] | null
  interface: string
  regex: string
  command: string
  // 局域网设备的 DHCPv6 DUID，type 为 dhcpLease 时使用
  duid?: string
}

// DHCPv6Device 对应 GET /api/ddns/dhcpv6-leases 返回的设备（按 DUID 汇总）
export interface DHCPv6Device {
  duid: string
  hostname: string
  interface: string
  addrs: string[]
  // 不填筛选正则时会选用的公网地址，没有时为空
  address: string
}

export interface NetInterface {
  name: string
  addrs: string[]
}

const { t } = useI18n()
const props = defineProps<{ family: 4 | 6; interfaces: NetInterface[] }>()
const model = defineModel<IPSource>({ required: true })
const testing = ref(false)
const result = ref('')
const resultError = ref(false)
const interfaces = computed(() => props.interfaces)

const leases = ref<DHCPv6Device[]>([])
const leasesLoading = ref(false)
const leasesLoaded = ref(false)
const leasesError = ref('')

// 下拉框显示主机名与 DUID，没有主机名时只显示 DUID
function deviceLabel(d: DHCPv6Device) {
  return d.hostname ? `${d.hostname} (${d.duid})` : d.duid
}

// 读取路由器当前的 DHCPv6 租约；非 OpenWrt 时后端返回原因，仍可手填 DUID
async function loadLeases() {
  leasesLoading.value = true
  try {
    leases.value = await api.get<DHCPv6Device[]>('/api/ddns/dhcpv6-leases')
    leasesError.value = ''
  } catch (e) {
    leases.value = []
    leasesError.value = (e as Error).message
  } finally {
    leasesLoading.value = false
    leasesLoaded.value = true
  }
}

// 选中这种方式时才读取租约，其他方式不发请求
watch(
  () => model.value.enable && model.value.type === 'dhcpLease',
  (on) => {
    if (on && !leasesLoaded.value && !leasesLoading.value) {
      void loadLeases()
    }
  },
  { immediate: true },
)

// 输入框保留原始文本，回车可正常换行（见 useListText）
const urlsText = useListText(() => model.value.urls, (v) => (model.value.urls = v), { split: splitLines })

async function test() {
  testing.value = true
  result.value = ''
  try {
    const r = await api.post<{ ip: string }>('/api/ddns/iptest', { source: model.value, family: props.family })
    result.value = t('ipSourceEditor.fetchSuccess', { ip: r.ip })
    resultError.value = false
  } catch (e) {
    result.value = (e as Error).message
    resultError.value = true
  } finally {
    testing.value = false
  }
}
</script>

<style scoped>
.iface-addrs {
  float: right;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  margin-left: var(--g-space-6);
}
.lease-row {
  display: flex;
  gap: var(--g-space-3);
  width: 100%;
}
.lease-select {
  flex: 1;
  min-width: 0;
}
.lease-hint {
  width: 100%;
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  margin-top: var(--g-space-1);
  color: var(--el-text-color-secondary);
}
.lease-hint.err {
  color: var(--el-color-danger);
  word-break: break-all;
}
.result {
  margin-left: var(--g-space-5);
  word-break: break-all;
  font-size: var(--g-fs-md);
  color: var(--el-color-success);
}
.result.err {
  color: var(--el-color-danger);
}
</style>

<style>
/* 租约下拉选项为两行：主机名与地址、DUID，下拉层挂在 body 上，不能用 scoped */
.dhcp-lease-popper .el-select-dropdown__item {
  height: auto;
  line-height: 1.4;
  padding-top: var(--g-space-2);
  padding-bottom: var(--g-space-2);
}
.dhcp-lease-popper .lease-line {
  display: flex;
  justify-content: space-between;
  gap: var(--g-space-6);
}
.dhcp-lease-popper .lease-host {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dhcp-lease-popper .lease-host.dim {
  color: var(--el-text-color-secondary);
}
.dhcp-lease-popper .lease-addr,
.dhcp-lease-popper .lease-duid {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.dhcp-lease-popper .lease-addr {
  text-align: right;
}
</style>
