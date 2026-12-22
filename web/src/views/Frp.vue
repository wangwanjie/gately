<template>
  <div>
    <PageHeader :title="t('frp.title')" doc="modules/tunnels#frp" :desc="t('frp.desc')" :icon="Waypoints">
      <ResetConfigButton v-if="!readonly" base="/api/frp" :desc="t('components.resetConfig.frp')" @done="onReset" />
      <el-button v-if="!readonly" :icon="FileUp" @click="openImport">{{ t('frp.importConfig') }}</el-button>
    </PageHeader>

    <el-tabs v-model="tab">
      <el-tab-pane :label="t('frp.clientTab')" name="client">
        <div class="g-card">
          <div class="g-card-head g-sticky-bar">
            <div class="g-card-title"><Plug :size="16" />{{ t('frp.clientInstances') }} <span v-if="settings?.frpc.version" class="g-card-desc">{{ settings.frpc.version }}</span></div>
            <div class="head-actions">
              <ListTools :gl="glClients" size="small" />
              <CompactToggle v-model="compactClients" size="small" />
              <el-button v-if="!readonly" type="primary" size="small" :icon="Plus" @click="openClient()">{{ t('frp.addClient') }}</el-button>
            </div>
          </div>
          <div class="g-card-body">
            <ListSkeleton v-if="!loaded" grid :rows="2" />
            <GroupedList v-else :gl="glClients" :error="loadError" @retry="load" :compact="compactClients" grid :empty-text="t('frp.noClients')" :empty-image-size="60">
              <template v-if="!readonly" #empty>
                <el-button type="primary" size="small" :icon="Plus" @click="openClient()">{{ t('frp.addClient') }}</el-button>
              </template>
              <template #item="{ it, item: c, sorting, bind }">
                <EntityCard v-bind="bind" :off="!c.enable" :compact="compactClients || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openClient(c)">
                  <template v-if="sorting" #lead>
                    <SortCheck :gl="glClients" :id="it.id" />
                  </template>
                  <template #title>{{ c.name }}</template>
                  <template #sub><span class="mono">{{ hostPort(c.serverAddr || t('frp.notFilled'), c.serverPort) }}</span><template v-if="c.remark"> · {{ c.remark }}</template></template>
                  <template #status><StatusBadge v-bind="instanceBadge(c)" /></template>
                  <Field :label="t('frp.protocol')" mono>{{ c.protocol || 'tcp' }}</Field>
                  <Field v-if="c.user" :label="t('frp.user')" mono>{{ c.user }}</Field>
                  <Field :label="t('frp.proxies')" mono>{{ proxyStats(proxiesOf(c.key)) }}</Field>
                  <Field v-if="clientRuntime(c)" :label="t('frp.proxyRuntime')" mono>
                    <span :class="{ 'rt-bad': clientRuntime(c)!.bad }" :title="runtime.clients[c.key]?.error">{{ clientRuntimeText(clientRuntime(c)!) }}</span>
                  </Field>
                  <Field v-if="accessSummary(c)" :label="t('frp.accessAddr')" mono>{{ accessSummary(c) }}</Field>
                  <template v-if="sorting" #actions>
                    <SortMoves :gl="glClients" :it="it" />
                  </template>
                  <template v-else #actions>
                    <el-switch :model-value="c.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: c.name || '-' })" size="small" @change="(v: boolean | string | number) => toggleInstance('clients', c.key, Boolean(v))" />
                    <RowActions :items="clientActions(c)" />
                  </template>
                </EntityCard>
              </template>
            </GroupedList>
          </div>
        </div>

        <div class="g-card">
          <div class="g-card-head g-sticky-bar g-sticky-desktop">
            <div class="g-card-title"><ArrowRightLeft :size="16" />{{ t('frp.proxies') }} <span class="g-card-desc">{{ t('frp.proxiesDesc') }}</span></div>
            <div class="head-actions">
              <ListTools :gl="glProxies" size="small" :placeholder="t('frp.proxyFilterPlaceholder')" />
              <el-select v-if="clients.length > 1" v-model="proxyFilter" size="small" class="w-160" :disabled="glProxies.sortMode.value" :empty-values="[null, undefined]">
                <el-option :label="t('frp.allClients')" value="" />
                <el-option v-for="c in clients" :key="c.key" :label="c.name" :value="c.key" />
              </el-select>
              <CompactToggle v-model="compactProxies" size="small" />
              <el-tooltip v-if="!readonly" :content="t('frp.needClient')" :disabled="clients.length > 0" placement="top">
                <span><el-button size="small" :icon="Plus" :disabled="!clients.length" @click="openProxy()">{{ t('frp.addProxy') }}</el-button></span>
              </el-tooltip>
            </div>
          </div>
          <div class="g-card-body">
            <ListSkeleton v-if="!loaded" grid :rows="2" />
            <GroupedList v-else :gl="glProxies" :error="loadError" @retry="load" :compact="compactProxies" grid :empty-text="t('frp.noProxies')" :empty-image-size="60">
              <template v-if="!readonly && clients.length" #empty>
                <el-button size="small" :icon="Plus" @click="openProxy()">{{ t('frp.addProxy') }}</el-button>
              </template>
              <template #item="{ it, item: p, sorting, bind }">
                <EntityCard v-bind="bind" :off="!p.enable || !clientOf(p)?.enable" :compact="compactProxies || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openProxy(p)">
                  <template v-if="sorting" #lead>
                    <SortCheck :gl="glProxies" :id="it.id" />
                  </template>
                  <template #title>{{ p.name }}</template>
                  <template v-if="p.remark" #sub>{{ p.remark }}</template>
                  <template #status>
                    <el-tag v-if="clients.length > 1" size="small" effect="plain">{{ clientOf(p)?.name ?? '—' }}</el-tag>
                    <el-tag size="small" type="info">{{ p.type }}</el-tag>
                    <StatusBadge v-if="proxyRuntime(p)" v-bind="proxyBadge(proxyRuntime(p)!)" data-test="frp-proxy-status" />
                  </template>
                  <Field :label="t('frp.local')" mono>{{ p.localIp }}:{{ p.localPort }}</Field>
                  <Field v-if="p.type === 'tcp' || p.type === 'udp'" :label="t('frp.remotePort')" mono>{{ p.remotePort }}</Field>
                  <Field v-else-if="p.type === 'http' || p.type === 'https'" :label="t('frp.domain')" mono>
                    <!-- 实例填写了访问端口时域名可点击打开、复制完整地址；通配域名、排序模式与未填写端口时显示纯文本 -->
                    <div v-for="d in proxyDomains(p, clientOf(p)?.access)" :key="d.domain">
                      <UrlLink v-if="d.link && !sorting" :href="d.link.href" :text="d.domain" :copy-value="d.link.text" :title="d.link.text" />
                      <template v-else>{{ d.domain }}</template>
                    </div>
                    <div v-if="p.subdomain && !clientOf(p)?.access?.subdomainHost">{{ t('frp.subdomainSuffix', { sub: p.subdomain }) }}</div>
                  </Field>
                  <Field v-if="proxyRuntime(p)?.err" :label="t('frp.proxyError')" wide>
                    <span class="rt-bad">{{ proxyRuntime(p)!.err }}</span>
                  </Field>
                  <template v-if="sorting" #actions>
                    <SortMoves :gl="glProxies" :it="it" />
                  </template>
                  <template v-else #actions>
                    <el-switch :model-value="p.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: p.name || '-' })" size="small" @change="(v: boolean | string | number) => toggleProxy(p, Boolean(v))" />
                    <RowActions :items="proxyActions(p)" />
                  </template>
                </EntityCard>
              </template>
            </GroupedList>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane :label="t('frp.serverTab')" name="server">
        <div class="g-card">
          <div class="g-card-head g-sticky-bar">
            <div class="g-card-title"><Server :size="16" />{{ t('frp.serverInstances') }} <span v-if="settings?.frps.version" class="g-card-desc">{{ settings.frps.version }}</span></div>
            <div class="head-actions">
              <ListTools :gl="glServers" size="small" />
              <CompactToggle v-model="compactServers" size="small" />
              <el-button v-if="!readonly" type="primary" size="small" :icon="Plus" @click="openServer()">{{ t('frp.addServer') }}</el-button>
            </div>
          </div>
          <div class="g-card-body">
            <ListSkeleton v-if="!loaded" grid :rows="2" />
            <GroupedList v-else :gl="glServers" :error="loadError" @retry="load" :compact="compactServers" grid :empty-text="t('frp.noServers')" :empty-image-size="60">
              <template v-if="!readonly" #empty>
                <el-button type="primary" size="small" :icon="Plus" @click="openServer()">{{ t('frp.addServer') }}</el-button>
              </template>
              <template #item="{ it, item: s, sorting, bind }">
                <EntityCard v-bind="bind" :off="!s.enable" :compact="compactServers || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openServer(s)">
                  <template v-if="sorting" #lead>
                    <SortCheck :gl="glServers" :id="it.id" />
                  </template>
                  <template #title>{{ s.name }}</template>
                  <template #sub><span class="mono">{{ hostPort(s.bindAddr, s.bindPort) }}</span><template v-if="s.remark"> · {{ s.remark }}</template></template>
                  <template #status><StatusBadge v-bind="instanceBadge(s)" /></template>
                  <Field v-if="s.enable && s.autoFirewall && s.firewall" :label="t('common.firewallTag')" wide>
                    <span class="fw-status" :class="{ 'is-failed': s.firewallFailed }">{{ s.firewall }}</span>
                  </Field>
                  <template v-if="s.enable && runtime.servers[s.key]">
                    <Field v-if="runtime.servers[s.key].running && runtime.servers[s.key].error" :label="t('frp.runtimeStatus')" wide>
                      <span class="rt-bad">{{ runtime.servers[s.key].error }}</span>
                    </Field>
                    <template v-else-if="runtime.servers[s.key].running">
                      <Field :label="t('frp.onlineClients')" mono>{{ runtime.servers[s.key].clients }}</Field>
                      <Field :label="t('frp.onlineProxies')" mono>{{ runtime.servers[s.key].proxies }}</Field>
                      <Field :label="t('frp.curConns')" mono>{{ runtime.servers[s.key].curConns }}</Field>
                    </template>
                  </template>
                  <Field v-if="s.kcpBindPort" label="KCP" mono>{{ s.kcpBindPort }}/udp</Field>
                  <Field v-if="s.quicBindPort" label="QUIC" mono>{{ s.quicBindPort }}/udp</Field>
                  <Field v-if="s.vhostHttpPort" :label="t('frp.httpPort')" mono>{{ s.vhostHttpPort }}</Field>
                  <Field v-if="s.vhostHttpsPort" :label="t('frp.httpsPort')" mono>{{ s.vhostHttpsPort }}</Field>
                  <Field v-if="s.subdomainHost" :label="t('frp.subdomainHost')" mono>{{ s.subdomainHost }}</Field>
                  <Field v-if="s.allowPorts" :label="t('frp.allowPorts')" mono>{{ s.allowPorts }}</Field>
                  <Field v-if="s.ipMode" :label="t('frp.ipAccess')">{{ s.ipMode === 'whitelist' ? t('frp.ipWhitelist') : t('frp.ipBlacklist') }}</Field>
                  <Field v-if="s.ipDenyList?.length || s.ipDenySets?.length" :label="t('ipAccessEditor.ipDeny')" mono>{{ (s.ipDenyList?.length ?? 0) + (s.ipDenySets?.length ?? 0) }}</Field>
                  <Field v-if="s.rejected" :label="t('frp.loginRejected')" mono>{{ s.rejected }}</Field>
                  <Field v-if="s.dashboardPort" :label="t('frp.dashboard')" mono>{{ hostPort(s.dashboardAddr, s.dashboardPort) }}</Field>
                  <template v-if="sorting" #actions>
                    <SortMoves :gl="glServers" :it="it" />
                  </template>
                  <template v-else #actions>
                    <el-switch :model-value="s.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: s.name || '-' })" size="small" @change="(v: boolean | string | number) => toggleInstance('servers', s.key, Boolean(v))" />
                    <RowActions :items="serverActions(s)" />
                  </template>
                </EntityCard>
              </template>
            </GroupedList>
            <div class="form-help">{{ t('frp.firewallHelp') }}</div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <ProgramPathCard :title="t('frp.program')" :readonly="readonly" :saving="savingSettings" label-width="110px" @save="saveSettings">
      <el-form-item :label="t('frp.frpcPath')">
        <el-input v-model="frpcPath" :placeholder="settings?.frpc.binary || t('frp.autoFind')" class="mono" />
        <div v-if="settings?.frpc.error && clients.some((c) => c.enable)" class="form-help warn">{{ settings.frpc.error }}</div>
      </el-form-item>
      <el-form-item :label="t('frp.frpsPath')">
        <el-input v-model="frpsPath" :placeholder="settings?.frps.binary || t('frp.autoFind')" class="mono" />
        <div v-if="settings?.frps.error && servers.some((s) => s.enable)" class="form-help warn">{{ settings.frps.error }}</div>
      </el-form-item>
    </ProgramPathCard>

    <!-- 在线安装、更新与卸载都会修改程序，只读账号不显示 -->
    <ProgramInstall v-if="!readonly" :key="resetCount" base="/api/frp" :active-paths="[settings?.frpc.binary, settings?.frps.binary]" @changed="load" />

    <LogCard url="/api/frp/logs" :clearable="!readonly" />

    <FrpsStatus ref="statusDialog" />

    <!-- 编辑与导入弹窗按需加载，第一次打开时才下载 -->
    <component :is="clientDialog.component" v-if="clientDialog.mounted.value" :ref="clientDialog.bind" :servers="servers" :groups="glClients.groupNames.value" :names="clients.map((x) => x.name)" @saved="load" />
    <component :is="serverDialog.component" v-if="serverDialog.mounted.value" :ref="serverDialog.bind" :groups="glServers.groupNames.value" :names="servers.map((x) => x.name)" @saved="load" />
    <component :is="proxyDialog.component" v-if="proxyDialog.mounted.value" :ref="proxyDialog.bind" :clients="clients" :proxies="proxies" :groups="glProxies.groupNames.value" :default-client="proxyFilter || clients[0]?.key || ''" @saved="load" />
    <component :is="importDialog.component" v-if="importDialog.mounted.value" :ref="importDialog.bind" :targets="tab === 'client' ? clients : servers" @imported="onImported" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Activity, ArrowRightLeft, CopyPlus, Eye, FileUp, Pencil, Plug, Plus, RefreshCw, Server, Trash2, Waypoints } from 'lucide-vue-next'
import { api, errorText } from '../api'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import CompactToggle from '../components/CompactToggle.vue'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import UrlLink from '../components/UrlLink.vue'
import ProgramInstall from '../components/ProgramInstall.vue'
import ProgramPathCard from '../components/ProgramPathCard.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import RowActions, { type RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget } from '../objectLogs'
import FrpsStatus from '../components/FrpsStatus.vue'
import ResetConfigButton from '../components/ResetConfigButton.vue'
import type FrpClientDialog from '../components/frp/FrpClientDialog.vue'
import type FrpServerDialog from '../components/frp/FrpServerDialog.vue'
import type FrpProxyDialog from '../components/frp/FrpProxyDialog.vue'
import type FrpImportDialog from '../components/frp/FrpImportDialog.vue'
import { useLazyDialog } from '../composables/useLazyDialog'
import { usePolling } from '../composables/usePolling'
import { isReadonly as readonly } from '../nav'
import {
  accessSummary,
  clientRuntimeSummary,
  hostPort,
  proxyDomains,
  proxyStats,
  type ClientProxyRuntime,
  type ClientView,
  type InstanceState,
  type Proxy,
  type RuntimeView,
  type ServerView,
  type SettingsView,
} from '../frp'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 首次加载完成前显示骨架屏，避免先闪出空状态
const loaded = ref(false)

const tab = ref('client')
const clients = ref<ClientView[]>([])
const servers = ref<ServerView[]>([])
const proxies = ref<Proxy[]>([])
const settings = ref<SettingsView>()
const frpcPath = ref('')
const frpsPath = ref('')
const savingSettings = ref(false)
// proxyFilter 为代理列表只显示的 frpc 实例 key，空表示全部
const proxyFilter = ref('')
// 定时刷新，标签页在后台时暂停
const polling = usePolling(refresh, 5000)

// 编辑与导入对话框（各自管理表单、校验与保存）
const clientDialog = useLazyDialog<InstanceType<typeof FrpClientDialog>>(() => import('../components/frp/FrpClientDialog.vue'))
const serverDialog = useLazyDialog<InstanceType<typeof FrpServerDialog>>(() => import('../components/frp/FrpServerDialog.vue'))
const proxyDialog = useLazyDialog<InstanceType<typeof FrpProxyDialog>>(() => import('../components/frp/FrpProxyDialog.vue'))
const importDialog = useLazyDialog<InstanceType<typeof FrpImportDialog>>(() => import('../components/frp/FrpImportDialog.vue'))

// 三个列表各自的视图、搜索、分组与排序；顺序与分组的修改不会重启实例
const compactClients = useCompactView('frp.clients')
const compactServers = useCompactView('frp.servers')
const compactProxies = useCompactView('frp.proxies')
const glClients = useGroupedList<ClientView>({
  storageKey: 'frp.clients.groups',
  items: () => clients.value,
  base: '/api/frp/clients',
  reload: load,
  matches: (c, q) => [c.name, c.group ?? '', c.remark, c.serverAddr].join('\n').toLowerCase().includes(q),
})
const glServers = useGroupedList<ServerView>({
  storageKey: 'frp.servers.groups',
  items: () => servers.value,
  base: '/api/frp/servers',
  reload: load,
  matches: (sv, q) => [sv.name, sv.group ?? '', sv.remark, sv.bindAddr].join('\n').toLowerCase().includes(q),
})
// 代理可按 frpc 实例筛选；排序模式下显示全部代理，保证调整的是完整顺序
const glProxies = useGroupedList<Proxy>({
  storageKey: 'frp.proxies.groups',
  items: () => proxies.value,
  base: '/api/frp/proxies',
  reload: load,
  filterKey: proxyFilter,
  visible: (p) => !proxyFilter.value || p.client === proxyFilter.value,
  matches: (p, q) =>
    [p.name, p.group ?? '', p.remark, p.type, `${p.localIp}:${p.localPort}`, String(p.remotePort || ''), ...(p.customDomains ?? []), p.subdomain ?? '', clientOf(p)?.name ?? '']
      .join('\n')
      .toLowerCase()
      .includes(q),
})

function proxiesOf(key: string): Proxy[] {
  return proxies.value.filter((p) => p.client === key)
}

function clientOf(p: Proxy): ClientView | undefined {
  return clients.value.find((c) => c.key === p.client)
}

const runtime = ref<RuntimeView>({ clients: {}, servers: {} })
const statusDialog = ref<InstanceType<typeof FrpsStatus>>()

// loadRuntime 读取实例运行状态；没有启用的实例时不请求。失败时保留上一次的结果，不影响列表
async function loadRuntime() {
  if (!clients.value.some((c) => c.enable) && !servers.value.some((s) => s.enable)) {
    runtime.value = { clients: {}, servers: {} }
    return
  }
  try {
    runtime.value = await api.get<RuntimeView>('/api/frp/status')
  } catch {
    // 运行状态只是附加信息，读取失败时不提示
  }
}

// proxyRuntime 返回代理在所属 frpc 中的运行状态；实例或代理未启用时没有
function proxyRuntime(p: Proxy): ClientProxyRuntime | undefined {
  if (!p.enable || !clientOf(p)?.enable) {
    return undefined
  }
  return runtime.value.clients[p.client]?.proxies.find((x) => x.name === p.name)
}

function proxyBadge(r: ClientProxyRuntime): { type: StatusType; text: string; title?: string } {
  switch (r.status) {
    case 'running':
      return { type: 'running', text: t('common.running'), title: r.remoteAddr ? t('frp.proxyRemote', { addr: r.remoteAddr }) : undefined }
    case 'start error':
      return { type: 'error', text: t('frp.proxyStartError'), title: r.err }
    case 'check failed':
      return { type: 'error', text: t('frp.proxyCheckFailed'), title: r.err }
    case 'new':
    case 'wait start':
      return { type: 'pending', text: t('frp.proxyWaitStart'), title: r.err }
    case 'closed':
      return { type: 'off', text: t('frp.proxyClosed') }
  }
  return { type: 'info', text: r.status, title: r.err }
}

// clientRuntime 汇总 frpc 实例的代理运行情况，实例未启用或未运行时为 null
function clientRuntime(c: ClientView) {
  return clientRuntimeSummary(c.enable, runtime.value.clients[c.key])
}

// clientRuntimeText 显示“运行中 / 已启用”，读取运行状态失败时显示原因
function clientRuntimeText(s: NonNullable<ReturnType<typeof clientRuntime>>): string {
  if (s.unavailable) {
    return t('frp.runtimeUnavailable')
  }
  return t('frp.proxyRunningCount', { running: s.running, total: s.total })
}

function instanceBadge(v: { enable: boolean } & InstanceState): { type: StatusType; text: string; title?: string } {
  if (!v.enable) {
    return { type: 'off', text: t('frp.disabled') }
  }
  if (v.error) {
    return { type: 'error', text: t('frp.startFailed'), title: v.error }
  }
  return v.state.running ? { type: 'running', text: t('common.running') } : { type: 'warn', text: t('frp.notRunning') }
}

// viewAction 为只读账号唯一的行内操作
function viewAction(run: () => void): RowAction[] {
  return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run }]
}

// clientActions 返回 frpc 实例卡片的行内操作；删除实例会一并删除其下的代理，确认文案写明数量
function clientActions(c: ClientView): RowAction[] {
  if (readonly.value) {
    return [...viewAction(() => openClient(c)), logAction(() => objectTarget('frp', c))]
  }
  const n = proxiesOf(c.key).length
  return [
    { key: 'restart', label: t('common.restart'), icon: RefreshCw, disabled: !c.enable, run: () => restart('clients', c.key) },
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openClient(c) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openClient(c, true) },
    logAction(() => objectTarget('frp', c)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: n ? t('frp.confirmDeleteClientProxies', { count: n }) : t('frp.confirmDeleteClient'), run: () => removeInstance('clients', c.key) },
  ]
}

// proxyLogTarget 代理没有独立的日志来源：打开所属 frpc 实例的日志，并以代理名称作为关键词筛选
function proxyLogTarget(p: Proxy) {
  const c = clientOf(p)
  return objectTarget('frp', { key: c?.key, name: c?.name ?? '' }, { filters: { q: p.name } })
}

function proxyActions(p: Proxy): RowAction[] {
  if (readonly.value) {
    return [...viewAction(() => openProxy(p)), logAction(() => proxyLogTarget(p))]
  }
  return [
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openProxy(p) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openProxy(p, true) },
    logAction(() => proxyLogTarget(p)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('frp.confirmDeleteProxy'), run: () => removeProxy(p) },
  ]
}

// serverActions 返回 frps 实例卡片的行内操作；运行状态是只读信息，只读账号也可查看
function serverActions(s: ServerView): RowAction[] {
  const status: RowAction = { key: 'status', label: t('frp.runtimeStatus'), icon: Activity, disabled: !s.enable, primary: true, run: () => statusDialog.value?.open(s.key, s.name) }
  if (readonly.value) {
    return [status, ...viewAction(() => openServer(s)), logAction(() => objectTarget('frp', s))]
  }
  return [
    status,
    { key: 'restart', label: t('common.restart'), icon: RefreshCw, disabled: !s.enable, run: () => restart('servers', s.key) },
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openServer(s) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openServer(s, true) },
    logAction(() => objectTarget('frp', s)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('frp.confirmDeleteServer'), run: () => removeInstance('servers', s.key) },
  ]
}

async function load() {
  try {
    const [c, s, p, st] = await Promise.all([
      api.get<ClientView[]>('/api/frp/clients'),
      api.get<ServerView[]>('/api/frp/servers'),
      api.get<Proxy[]>('/api/frp/proxies'),
      api.get<SettingsView>('/api/frp/settings'),
    ])
    clients.value = c
    servers.value = s
    proxies.value = p
    settings.value = st
    frpcPath.value = st.settings.frpcPath
    frpsPath.value = st.settings.frpsPath
    if (proxyFilter.value && !c.some((x) => x.key === proxyFilter.value)) {
      proxyFilter.value = ''
    }
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loaded.value = true
  }
  await loadRuntime()
}

// refresh 只刷新实例运行状态，不影响正在编辑的表单
async function refresh() {
  try {
    const [c, s] = await Promise.all([api.get<ClientView[]>('/api/frp/clients'), api.get<ServerView[]>('/api/frp/servers')])
    clients.value = c
    servers.value = s
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
    // 轮询失败时保留上一次的状态
  }
  await loadRuntime()
}

// resetCount 在恢复默认配置后递增，让在线安装卡片重新读取下载代理
const resetCount = ref(0)

async function onReset() {
  resetCount.value++
  await load()
}

async function saveSettings() {
  savingSettings.value = true
  try {
    await api.put('/api/frp/settings', { frpcPath: frpcPath.value, frpsPath: frpsPath.value })
    ElMessage.success(t('common.saved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    savingSettings.value = false
  }
}

// ---- 实例 ----

// openClient 打开客户端实例编辑框：copy 为 true 时以 c 为模板新建副本（不复制其下的代理）
function openClient(c?: ClientView, copy = false) {
  clientDialog.open(c, copy)
}

// openServer 打开服务端实例编辑框：copy 为 true 时以 s 为模板新建副本
function openServer(s?: ServerView, copy = false) {
  serverDialog.open(s, copy)
}

async function toggleInstance(kind: 'clients' | 'servers', key: string, enable: boolean) {
  try {
    await api.put(`/api/frp/${kind}/${key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function restart(kind: 'clients' | 'servers', key: string) {
  try {
    await api.post(`/api/frp/${kind}/${key}/restart`)
    await refresh()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeInstance(kind: 'clients' | 'servers', key: string) {
  try {
    await api.del(`/api/frp/${kind}/${key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// ---- 代理 ----

// openProxy 打开代理编辑框：copy 为 true 时以 p 为模板新建副本
function openProxy(p?: Proxy, copy = false) {
  proxyDialog.open(p, copy)
}

async function toggleProxy(p: Proxy, enable: boolean) {
  try {
    await api.put(`/api/frp/proxies/${p.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeProxy(p: Proxy) {
  try {
    await api.del(`/api/frp/proxies/${p.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// ---- 导入 ----

function openImport() {
  importDialog.open(tab.value === 'client' ? 'client' : 'server')
}

// onImported 在导入后刷新数据；导入 frpc 配置时筛选到该实例，便于查看导入的代理
async function onImported(key: string | undefined) {
  await load()
  if (tab.value === 'client' && key) {
    proxyFilter.value = clients.value.length > 1 ? key : ''
  }
}

onMounted(() => {
  load()
  polling.start()
  // ?import=1 直接打开导入对话框（总览「开始使用」清单的「导入现有配置」）
  if (route.query.import && !readonly.value) {
    void router.replace({ query: {} })
    openImport()
  }
})
</script>

<style scoped>
/* 运行状态异常（代理启动失败、读取运行状态失败）时的文字颜色 */
.rt-bad {
  color: var(--el-color-danger);
  word-break: break-word;
}
.fw-status {
  overflow-wrap: anywhere;
}
.fw-status.is-failed {
  color: var(--el-color-warning);
}
.head-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-4);
}
.form-help.warn {
  color: var(--el-color-warning);
}
.w-160 {
  width: 160px;
}
</style>
