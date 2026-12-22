<template>
  <div>
    <PageHeader :title="t('protoRoute.title')" doc="modules/protoroute" :desc="t('protoRoute.desc')" :icon="Split">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('protoRoute.filterPlaceholder')" />
      <el-button v-if="!readonly" :icon="SlidersHorizontal" @click="openSettings">{{ t('protoRoute.globalSettings') }}</el-button>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('protoRoute.addRule') }}</el-button>
    </PageHeader>

    <ModuleBanner v-if="settings && !settings.enable && !readonly" :title="t('protoRoute.moduleOffTitle')" :loading="enabling" @enable="enableModule" />

    <!-- 首次加载完成前显示骨架屏，避免先闪出空状态 -->
    <ListSkeleton v-if="loading" />
    <GroupedList v-else :gl="gl" :error="loadError" @retry="load" :compact="compact" :empty-text="t('protoRoute.empty')" :count-text="(n: number) => t('protoRoute.groupCount', { count: n })">
      <template #empty>
        <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('protoRoute.addRule') }}</el-button>
      </template>
      <template #item="{ it, sorting, bind }">
        <EntityCard v-bind="bind" :compact="compact || sorting" :off="!it.item.enable || moduleOff" :clickable="!sorting" :click-label="t('common.edit')" @open="openEditor(it.item)">
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <el-switch v-else :model-value="it.item.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: it.item.name || '-' })" @change="(v: string | number | boolean) => toggle(it.item, Boolean(v))" />
          </template>
          <template #title>
            <span>{{ it.item.name || t('protoRoute.unnamed') }}</span>
            <span class="tags">
                <el-tag v-for="p in it.item.protocols" :key="p" size="small" effect="plain" class="mono">{{ p.toUpperCase() }}</el-tag>
              <el-tag v-if="it.item.autoFirewall" size="small" :type="it.item.firewallFailed ? 'warning' : 'info'">{{ t('common.firewallTag') }}</el-tag>
            </span>
          </template>
          <template v-if="it.item.remark" #sub>{{ it.item.remark }}</template>
          <template #status>
            <el-tooltip v-if="it.item.details?.length && it.item.enable" placement="top">
              <template #content>
                <div v-for="d in it.item.details" :key="d">{{ d }}</div>
              </template>
              <TriangleAlert :size="16" class="detail" />
            </el-tooltip>
            <StatusBadge v-bind="ruleStatus(it.item)" />
          </template>
          <Field :label="t('protoRoute.listen')" mono>{{ listenText(it.item) }}</Field>
          <!-- 自动放行防火墙的结果：放行失败（如没有权限）时用警告色 -->
          <Field v-if="it.item.enable && it.item.autoFirewall && it.item.firewall" :label="t('common.firewallTag')" wide>
            <span class="fw-status" :class="{ 'is-failed': it.item.firewallFailed }">{{ it.item.firewall }}</span>
          </Field>
          <Field :label="t('protoRoute.defaultTarget')" mono>
            <template v-if="it.item.targetWeb">
              <div>{{ t('protoRoute.targetWebText', { name: webName(it.item.targetWeb) }) }}</div>
              <span class="route-meta">{{ t('protoRoute.hits', { hits: it.item.stats.defaultConns ?? 0 }) }}</span>
            </template>
            <template v-else-if="it.item.targetAddresses?.length">
              <div v-for="addr in it.item.targetAddresses" :key="addr">
                {{ addr }}:{{ it.item.targetPorts || it.item.listenPorts }}
                <el-tag v-if="it.item.proxyProtocol" size="small" effect="plain">{{ it.item.proxyProtocol }}</el-tag>
              </div>
              <span class="route-meta">{{ t('protoRoute.hits', { hits: it.item.stats.defaultConns ?? 0 }) }}</span>
            </template>
            <span v-else class="route-meta">{{ t('protoRoute.defaultTargetNone', { rejected: it.item.stats.rejected ?? 0 }) }}</span>
          </Field>
          <Field :label="t('protoRoute.connections')">{{ t('protoRoute.connectionsValue', { active: it.item.stats.activeConns, total: it.item.stats.totalConns }) }}</Field>
          <Field :label="t('protoRoute.traffic')">↑ {{ formatBytes(it.item.stats.bytesOut) }} · ↓ {{ formatBytes(it.item.stats.bytesIn) }}</Field>
          <Field v-if="it.item.ipMode" :label="t('ipAccessEditor.title')">{{ it.item.ipMode === 'whitelist' ? t('ipAccessEditor.whitelist') : t('ipAccessEditor.blacklist') }}</Field>
          <Field v-if="it.item.ipDenyList?.length || it.item.ipDenySets?.length" :label="t('ipAccessEditor.ipDeny')" mono>{{ (it.item.ipDenyList?.length ?? 0) + (it.item.ipDenySets?.length ?? 0) }}</Field>
          <Field v-if="it.item.knock" :label="t('ipAccessEditor.knock')">{{ knockRuleName(it.item.knock) }}</Field>
          <Field v-if="it.item.stats.denied" :label="t('ipAccessEditor.denied')" mono>{{ it.item.stats.denied }}</Field>
          <Field v-if="it.item.stats.knockDenied" :label="t('protoRoute.knockDenied')" mono>{{ it.item.stats.knockDenied }}</Field>
          <Field :label="t('protoRoute.routes')" wide>
            <div v-for="(rt, i) in it.item.routes" :key="i" class="route-line" :class="{ 'route-off': rt.disabled }">
              <el-switch
                size="small"
                :model-value="!rt.disabled"
                :disabled="readonly || sorting || routeToggling === it.item.key"
                :title="rt.disabled ? t('protoRoute.routeEnableTip') : t('protoRoute.routeDisableTip')"
                @change="(v: string | number | boolean) => toggleRoute(it.item, i, Boolean(v))"
              />
              <el-tag size="small" type="info" effect="plain">{{ protoShort(rt.protocol) }}</el-tag>
              <span class="route-name">{{ routeTitle(rt) }}</span>
              <span v-if="rt.protocol === 'spa'" class="route-meta">→ {{ t('protoRoute.spaTarget') }}</span>
              <span v-else-if="rt.targetWeb" class="mono">→ {{ t('protoRoute.targetWebText', { name: webName(rt.targetWeb) }) }}</span>
              <span v-else class="mono">→ {{ routeTargetText(it.item, rt) }}</span>
              <el-tag v-if="rt.knock" size="small" type="warning" effect="plain">{{ t('protoRoute.routeKnockTag', { name: knockRuleName(rt.knock) }) }}</el-tag>
              <el-tag v-if="rt.proxyProtocol" size="small" effect="plain">{{ rt.proxyProtocol }}</el-tag>
              <el-tag v-for="a in rt.alpn ?? []" :key="a" size="small" effect="plain">{{ a }}</el-tag>
              <el-tag v-for="h in rt.headers ?? []" :key="h.name + ':' + h.value" size="small" effect="plain" type="success" data-test="pr-route-header">{{ h.name }}: {{ h.value }}</el-tag>
              <el-tag v-if="rt.disabled" size="small" type="info">{{ t('protoRoute.routeDisabled') }}</el-tag>
              <span class="route-meta">{{
                rt.domains?.length
                  ? t('protoRoute.routeMeta', { domains: rt.domains.length, hits: it.item.stats.routeConns?.[i] ?? 0 })
                  : t('protoRoute.hits', { hits: it.item.stats.routeConns?.[i] ?? 0 })
              }}</span>
            </div>
            <span v-if="!it.item.routes?.length" class="route-meta">{{ t('protoRoute.noRoutes') }}</span>
          </Field>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <template v-else #actions>
            <RowActions :items="actionsOf(it.item)" />
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <LogCard url="/api/protoroute/logs" :clearable="!readonly" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('protoRoute.editRule') : t('protoRoute.addRule')" width="760px" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" />
      <el-form ref="formRef" :model="editing" :rules="formRules" label-width="110px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('common.name')">
          <el-input v-model="editing.name" :placeholder="t('protoRoute.namePlaceholder')" />
        </el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('protoRoute.protocol')" prop="protocols" required>
          <el-checkbox-group v-model="editing.protocols">
            <el-checkbox v-for="p in protocols" :key="p.value" :value="p.value">{{ p.label }}</el-checkbox>
          </el-checkbox-group>
          <div class="form-help">{{ t('protoRoute.protocolHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('protoRoute.listenAddress')">
          <el-input v-model="editing.listenAddress" :placeholder="t('protoRoute.listenAddressPlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('protoRoute.listenPorts')" prop="listenPorts" required>
          <el-input v-model="editing.listenPorts" :placeholder="t('protoRoute.portsPlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('protoRoute.routes')">
          <div class="routes">
            <div v-for="(rt, i) in routeForms" :key="rt.id" class="route-card" :class="{ 'route-off': !rt.enabled }">
              <div class="route-head">
                <span class="route-index">{{ i + 1 }}</span>
                <el-switch v-model="rt.enabled" size="small" :title="rt.enabled ? t('protoRoute.routeDisableTip') : t('protoRoute.routeEnableTip')" />
                <el-select v-model="rt.protocol" size="small" class="route-proto">
                  <el-option v-for="p in routeProtocols" :key="p" :label="protoLabel(p)" :value="p" />
                </el-select>
                <el-input v-model="rt.name" size="small" :placeholder="t('protoRoute.routeNamePlaceholder')" class="route-title" />
                <el-button text size="small" :icon="ArrowUp" :disabled="i === 0" :aria-label="t('protoRoute.routeMoveUp')" :title="t('protoRoute.routeMoveUp')" @click="moveRoute(i, -1)" />
                <el-button text size="small" :icon="ArrowDown" :disabled="i === routeForms.length - 1" :aria-label="t('protoRoute.routeMoveDown')" :title="t('protoRoute.routeMoveDown')" @click="moveRoute(i, 1)" />
                <el-button text size="small" type="danger" :icon="Trash2" :aria-label="t('protoRoute.routeRemove')" :title="t('protoRoute.routeRemove')" @click="routeForms.splice(i, 1)" />
              </div>
              <el-input
                v-if="usesDomains(rt.protocol)"
                v-model="rt.domainsText"
                type="textarea"
                :autosize="{ minRows: 2, maxRows: 8 }"
                :placeholder="domainsPlaceholder(rt.protocol)"
              />
              <el-input v-if="rt.protocol === 'tls'" v-model="rt.alpnText" :placeholder="t('protoRoute.routeAlpnPlaceholder')" />
              <template v-if="rt.protocol === 'http'">
                <el-input
                  v-model="rt.headersText"
                  type="textarea"
                  :autosize="{ minRows: 2, maxRows: 6 }"
                  autocomplete="off"
                  spellcheck="false"
                  :placeholder="t('protoRoute.routeHeadersPlaceholder')"
                  data-test="pr-route-headers"
                />
                <div class="form-help">{{ t('protoRoute.routeHeadersHelp') }}</div>
              </template>
              <div v-if="protoHelp(rt.protocol)" class="form-help">{{ protoHelp(rt.protocol) }}</div>
              <div v-if="rt.protocol !== 'spa' && (webListeners.length || rt.targetWeb)" class="route-knock">
                <span class="route-knock-label">{{ t('protoRoute.targetWebLabel') }}</span>
                <el-select v-model="rt.targetWeb" size="small" clearable :placeholder="t('protoRoute.targetWebNone')" :empty-values="[null, undefined]" :value-on-clear="''" data-test="pr-route-web">
                  <el-option v-for="l in webOptions(rt.targetWeb)" :key="l.key" :label="l.label" :value="l.key" />
                </el-select>
              </div>
              <div v-if="rt.protocol !== 'spa' && rt.targetWeb" class="form-help">{{ t('protoRoute.targetWebHelp') }}</div>
              <div v-if="rt.protocol !== 'spa' && !rt.targetWeb" class="route-row">
                <el-input v-model="rt.targetsText" :placeholder="t('protoRoute.routeTargetsPlaceholder')" class="route-targets" />
                <el-input-number v-model="rt.targetPort" :min="0" :max="65535" :controls="false" :placeholder="t('protoRoute.routePortPlaceholder')" class="route-port" />
                <el-select v-model="rt.proxyProtocol" class="route-proxy" :empty-values="[null, undefined]">
                  <el-option :label="t('protoRoute.proxyProtocolOff')" value="" />
                  <el-option label="PROXY v1" value="v1" />
                  <el-option label="PROXY v2" value="v2" />
                </el-select>
              </div>
              <TargetHint
                v-if="rt.protocol !== 'spa' && !rt.targetWeb"
                :lines="splitList(rt.targetsText)"
                :ports="rt.targetPort ? String(rt.targetPort) : ''"
                @split="(v) => ((rt.targetsText = v.hosts.join(', ')), (rt.targetPort = v.port))"
              />
              <div v-if="rt.protocol !== 'spa' && (moduleBuilt('knock') || rt.knock)" class="route-knock">
                <span class="route-knock-label">{{ t('protoRoute.routeKnock') }}</span>
                <KnockSelect v-model="rt.knock" size="small" />
              </div>
            </div>
            <el-button :icon="Plus" size="small" @click="addRoute">{{ t('protoRoute.addRoute') }}</el-button>
            <div class="form-help">{{ t('protoRoute.routesHelp') }}</div>
            <div class="form-help">{{ t('protoRoute.routeSwitchHelp') }}</div>
          </div>
        </el-form-item>
        <el-form-item v-if="webListeners.length || editing.targetWeb" :label="t('protoRoute.targetWebLabel')">
          <el-select v-model="editing.targetWeb" clearable style="width: 260px" :placeholder="t('protoRoute.targetWebNone')" :empty-values="[null, undefined]" :value-on-clear="''" data-test="pr-default-web">
            <el-option v-for="l in webOptions(editing.targetWeb)" :key="l.key" :label="l.label" :value="l.key" />
          </el-select>
          <div class="form-help">{{ t('protoRoute.targetWebHelp') }}</div>
        </el-form-item>
        <el-form-item v-if="!editing.targetWeb" :label="t('protoRoute.defaultTarget')">
          <el-input v-model="targetsText" type="textarea" :rows="2" :placeholder="t('protoRoute.defaultTargetPlaceholder')" />
          <TargetHint
            :lines="targetsText.split(/[\n,]/)"
            :ports="editing.targetPorts"
            @split="(v) => ((targetsText = v.hosts.join('\n')), (editing.targetPorts = String(v.port)))"
          />
        </el-form-item>
        <el-form-item v-if="!editing.targetWeb" :label="t('protoRoute.targetPorts')">
          <el-input v-model="editing.targetPorts" :placeholder="t('protoRoute.targetPortsPlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('common.remark')">
          <el-input v-model="editing.remark" />
        </el-form-item>

        <el-divider content-position="left">{{ t('protoRoute.sectionBehavior') }}</el-divider>
        <el-form-item :label="t('common.enable')">
          <el-switch v-model="editing.enable" />
        </el-form-item>
        <el-form-item :label="t('common.autoFirewall')">
          <el-switch v-model="editing.autoFirewall" />
          <div class="form-help">{{ t('protoRoute.autoFirewallHelp') }}</div>
        </el-form-item>

        <!-- PROXY 协议、出站代理、识别超时、连接上限与来源访问控制收在「高级设置」里；打开已有规则时有改动的高级项会自动展开 -->
        <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
        <div v-show="adv.open.value">
          <el-form-item v-if="!editing.targetWeb" :label="t('protoRoute.defaultProxyProtocol')">
            <el-select v-model="editing.proxyProtocol" style="width: 160px" :empty-values="[null, undefined]">
              <el-option :label="t('protoRoute.proxyProtocolOff')" value="" />
              <el-option label="PROXY v1" value="v1" />
              <el-option label="PROXY v2" value="v2" />
            </el-select>
            <div class="help">{{ t('protoRoute.proxyProtocolHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('protoRoute.upstreamProxy')">
            <el-input v-model="editing.upstreamProxy" clearable autocomplete="off" spellcheck="false" :placeholder="t('protoRoute.upstreamProxyPlaceholder')" data-test="pr-upstream-proxy" />
            <div class="form-help">{{ t('protoRoute.upstreamProxyHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('protoRoute.sniffTimeout')">
            <el-input-number v-model="editing.sniffTimeout" :min="0" :max="60" :step="0.1" :precision="1" />
            <div class="form-help">{{ t('protoRoute.sniffTimeoutHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('protoRoute.maxConnections')">
            <el-input-number v-model="editing.maxConnections" :min="0" :max="100000" />
            <span class="help">{{ t('protoRoute.useGlobalDefault') }}</span>
          </el-form-item>
          <el-form-item :label="t('protoRoute.maxConnsPerSource')">
            <el-input-number v-model="editing.maxConnsPerSource" :min="0" :max="100000" />
            <span class="help">{{ t('protoRoute.useGlobalDefault') }}</span>
          </el-form-item>
          <IPAccessEditor v-model:mode="editing.ipMode" v-model:list="editing.ipList" v-model:sets="editing.ipSets" v-model:deny-list="editing.ipDenyList" v-model:deny-sets="editing.ipDenySets" v-model:knock="editing.knock" :note="t('protoRoute.ipAccessNote')" />
        </div>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <el-dialog v-model="settingsVisible" :title="t('protoRoute.settingsTitle')" width="560px" :fullscreen="isMobile" :before-close="settingsGuard.beforeClose">
      <el-form v-if="settingsForm" :model="settingsForm" label-width="170px" :label-position="labelPosition">
        <el-form-item :label="t('protoRoute.enableModule')"><el-switch v-model="settingsForm.enable" /></el-form-item>
        <el-form-item :label="t('protoRoute.defaultMaxConnections')"><el-input-number v-model="settingsForm.defaultMaxConnections" :min="1" /></el-form-item>
        <el-form-item :label="t('protoRoute.defaultMaxConnsPerSource')">
          <el-input-number v-model="settingsForm.defaultMaxConnsPerSource" :min="0" />
          <div class="form-help">{{ t('protoRoute.defaultMaxConnsPerSourceHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('protoRoute.perSourceExempt')">
          <el-select v-model="settingsForm.perSourceExempt" multiple filterable allow-create default-first-option :reserve-keyword="false" :placeholder="t('protoRoute.perSourceExemptPlaceholder')" style="width: 100%" />
          <div class="form-help">{{ t('protoRoute.perSourceExemptHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('protoRoute.dialTimeout')"><el-input-number v-model="settingsForm.dialTimeout" :min="1" :max="60" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter @cancel="settingsGuard.close()" @save="saveSettings" />
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { ArrowDown, ArrowUp, CopyPlus, Eye, Pencil, Plus, SlidersHorizontal, Split, Trash2, TriangleAlert } from 'lucide-vue-next'
import { api, errorText, formatBytes } from '../api'
import GroupedList from '../components/GroupedList.vue'
import GroupInput from '../components/GroupInput.vue'
import IPAccessEditor from '../components/IPAccessEditor.vue'
import { knockRuleName, useKnockRules } from '../composables/useKnockRules'
import KnockSelect from '../components/KnockSelect.vue'
import { isReadonly as readonly, moduleBuilt } from '../nav'
import EditFooter from '../components/EditFooter.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import RowActions, { type RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget } from '../objectLogs'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import { useAdvancedFields } from '../composables/useAdvancedFields'
import { validateForm } from '../composables/useFormValidate'
import { useEditGuard } from '../composables/useEditGuard'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import PageHeader from '../components/PageHeader.vue'
import ModuleBanner from '../components/ModuleBanner.vue'
import CompactToggle from '../components/CompactToggle.vue'
import EntityCard from '../components/EntityCard.vue'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import TargetHint from '../components/TargetHint.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'

interface Rule {
  key?: string
  name: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  protocols: string[]
  listenAddress: string
  listenPorts: string
  // 在本机防火墙自动放行监听成功的端口（仅 Linux）
  autoFirewall?: boolean
  routes: Route[]
  // 默认目标：未命中路由或无法识别协议时使用，地址留空表示直接断开
  targetAddresses: string[]
  targetPorts: string
  proxyProtocol: string
  // 默认目标为本机 Web 监听的 key，非空时与目标地址、端口、PROXY 协议互斥
  targetWeb?: string
  // 连接各路由与默认目标时使用的出站代理，空为直连，update 为设置中的更新代理，或 http://、socks5:// 地址
  upstreamProxy?: string
  // 等待客户端发来可识别数据的秒数，可带一位小数，0 为默认 5 秒
  sniffTimeout: number
  maxConnections: number
  // 单个来源（IPv4 地址、IPv6 /64）的最大并发连接数，0 使用全局默认值
  maxConnsPerSource?: number
  // 来源 IP 访问控制：ipMode 为 ''（关闭）、whitelist、blacklist；ipSets 为引用的订阅 IP 列表 key
  ipMode: string
  ipList: string[]
  ipSets: string[]
  // 优先拒绝名单：先于白名单、黑名单判断，与模式无关
  ipDenyList?: string[]
  ipDenySets?: string[]
  // knock 为端口敲门规则 key，非空时来源地址还必须敲门成功
  knock?: string
  remark: string
}

interface HeaderMatch {
  name: string
  value: string
}

interface Route {
  name: string
  // 为 true 时路由临时停用：配置保留但不参与匹配；缺省为启用
  disabled?: boolean
  // 路由匹配的协议，见 routeProtocols
  protocol: string
  // 仅 tls（SNI）与 http（Host）使用，留空匹配该协议的全部连接
  domains: string[]
  // 仅 tls 使用，客户端声明其中任一 ALPN 时匹配
  alpn: string[]
  // 仅 http 使用：请求头条件，全部满足时匹配；值不区分大小写，* 匹配任意字符
  headers?: HeaderMatch[]
  targetAddresses: string[]
  // 0 表示与监听端口相同
  targetPort: number
  proxyProtocol: string
  // 目标为本机 Web 监听的 key，非空时与目标地址、端口、PROXY 协议互斥
  targetWeb?: string
  // knock 为端口敲门规则 key：非空时只有敲门成功的来源才能使用此路由；敲门路由（spa）不设置
  knock?: string
}

// RouteForm 是编辑中的路由，域名、ALPN 与目标以文本形式编辑
interface RouteForm {
  id: number
  // 路由开关，保存时转换为 disabled
  enabled: boolean
  name: string
  protocol: string
  domainsText: string
  alpnText: string
  // 请求头条件，每行一条：名称: 匹配值
  headersText: string
  targetsText: string
  targetPort: number | undefined
  proxyProtocol: string
  targetWeb: string
  knock: string
}

interface RuleView extends Rule {
  running: boolean
  error?: string
  details?: string[]
  // 自动放行防火墙的结果说明与是否失败
  firewall?: string
  firewallFailed?: boolean
  stats: {
    activeConns: number
    totalConns: number
    bytesIn: number
    bytesOut: number
    // 各路由累计连接、默认目标累计连接、未命中且没有默认目标被断开的连接
    routeConns?: number[]
    defaultConns?: number
    rejected?: number
    // 不满足来源 IP 访问控制而被断开的连接
    denied?: number
    // 没有有效敲门授权而被断开的连接
    knockDenied?: number
  }
}

interface Settings {
  enable: boolean
  defaultMaxConnections: number
  // 单个来源的默认最大并发连接数，0 为最大连接数的一半
  defaultMaxConnsPerSource: number
  // 不受单来源上限约束的来源（IP 或 CIDR），例如公网中转或前置代理
  perSourceExempt: string[] | null
  dialTimeout: number
}

// 分流路由可识别的协议，顺序即下拉列表的顺序
const routeProtocols = [
  'tls',
  'http',
  'ssh',
  'rdp',
  'socks',
  'openvpn',
  'minecraft',
  'rtsp',
  'sip',
  'xmpp',
  'mqtt',
  'amqp',
  'postgresql',
  'redis',
  'smb',
  'git',
  'irc',
  'adb',
  'bittorrent',
  'spa',
  'timeout',
]

// 协议分流只处理 TCP
const protocols = [
  { value: 'tcp', label: 'TCP' },
  { value: 'tcp4', label: 'TCP4' },
  { value: 'tcp6', label: 'TCP6' },
]

const { t, te } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 读取端口敲门规则目录，卡片上显示“需要敲门”的规则名称
useKnockRules()
const compact = useCompactView('protoroute')
const { isMobile, labelPosition } = useFormLayout()
const rules = ref<RuleView[]>([])
const loading = ref(true)
const editorVisible = ref(false)
const saving = ref(false)
const editing = ref<Rule>(emptyRule())
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
const targetsText = ref('')
const routeForms = ref<RouteForm[]>([])
// 正在切换路由开关的规则 key，期间禁用该规则的路由开关，避免连续点击以旧数据覆盖
const routeToggling = ref('')
let routeSeq = 0
const settings = ref<Settings>()
const settingsForm = ref<Settings>()
const settingsVisible = ref(false)
const enabling = ref(false)
// 定时刷新，标签页在后台时暂停
const polling = usePolling(load, 3000)
// 编辑弹窗的未保存保护：Esc、遮罩、关闭按钮、路由离开、刷新与搜索跳转都会先询问；只读查看不保护
// targetsText 与 routeForms 是保存时转换成 targetAddresses / routes 的独立缓冲，一并纳入比较
const editorGuard = useEditGuard({ visible: editorVisible, value: () => [editing.value, targetsText.value, routeForms.value], disabled: () => readonly.value })
const settingsGuard = useEditGuard({ visible: settingsVisible, value: () => settingsForm.value, disabled: () => readonly.value })
// 只读查看时编辑入口显示为「查看」
const formRef = ref<FormInstance>()
// 与后端校验一致：至少选择一种协议，监听端口必填
const formRules = computed<FormRules>(() => ({
  protocols: [{ type: 'array', required: true, min: 1, message: t('protoRoute.protocolRequired'), trigger: 'change' }],
  listenPorts: [{ required: true, whitespace: true, message: t('protoRoute.listenPortsRequired'), trigger: 'blur' }],
}))
// 高级设置：与默认值不同的字段计数，打开编辑框时有改动则自动展开
const adv = useAdvancedFields(() => {
  const r = editing.value
  return [
    !r.targetWeb && !!r.proxyProtocol,
    !!r.upstreamProxy,
    (r.sniffTimeout ?? 0) > 0,
    r.maxConnections > 0,
    (r.maxConnsPerSource ?? 0) > 0,
    !!r.ipMode || !!r.ipDenyList?.length || !!r.ipDenySets?.length || !!r.knock,
  ]
})

// actionsOf 返回卡片的行内操作；只读账号只保留查看
function actionsOf(r: RuleView): RowAction[] {
  if (readonly.value) {
    return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run: () => openEditor(r) }, logAction(() => objectTarget('protoroute', r))]
  }
  return [
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openEditor(r) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openEditor(r, true) },
    logAction(() => objectTarget('protoroute', r)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('protoRoute.deleteConfirm'), run: () => remove(r) },
  ]
}

const moduleOff = computed(() => settings.value?.enable === false)
// 列表的筛选、分组与排序；顺序与分组的修改不会重启监听
const gl = useGroupedList<RuleView>({
  storageKey: 'protoroute.groups',
  items: () => rules.value,
  base: '/api/protoroute/rules',
  reload: load,
  matches: (r, q) =>
    [
      r.name,
      r.group ?? '',
      r.remark,
      listenText(r),
      ...(r.targetAddresses ?? []),
      ...(r.routes ?? []).flatMap((rt) => [rt.name, protoLabel(rt.protocol), ...(rt.domains ?? []), ...(rt.alpn ?? []), ...(rt.headers ?? []).map((h) => `${h.name}: ${h.value}`), ...(rt.targetAddresses ?? [])]),
    ]
      .join('\n')
      .toLowerCase()
      .includes(q),
})

function emptyRule(): Rule {
  return {
    name: '',
    enable: true,
    group: '',
    protocols: ['tcp'],
    listenAddress: '',
    listenPorts: '',
    autoFirewall: false,
    routes: [],
    targetAddresses: [],
    targetPorts: '',
    proxyProtocol: '',
    targetWeb: '',
    upstreamProxy: '',
    sniffTimeout: 0,
    maxConnections: 0,
    maxConnsPerSource: 0,
    ipMode: '',
    ipList: [],
    ipSets: [],
    ipDenyList: [],
    ipDenySets: [],
    knock: '',
    remark: '',
  }
}

// protoLabel 返回路由协议在下拉列表中的完整名称
function protoLabel(p?: string) {
  return t(`protoRoute.proto.${p || 'tls'}`)
}

// protoShort 是卡片上路由的协议短名，等待超时需要翻译，其他协议名直接显示
function protoShort(p?: string) {
  const names: Record<string, string> = {
    tls: 'TLS',
    http: 'HTTP',
    ssh: 'SSH',
    rdp: 'RDP',
    socks: 'SOCKS',
    openvpn: 'OpenVPN',
    xmpp: 'XMPP',
    mqtt: 'MQTT',
    postgresql: 'PostgreSQL',
    rtsp: 'RTSP',
    sip: 'SIP',
    minecraft: 'Minecraft',
    redis: 'Redis',
    amqp: 'AMQP',
    smb: 'SMB',
    git: 'Git',
    bittorrent: 'BitTorrent',
    adb: 'ADB',
    irc: 'IRC',
    spa: t('protoRoute.protoSpaShort'),
  }
  return p === 'timeout' ? t('protoRoute.protoTimeoutShort') : (names[p || 'tls'] ?? p)
}

// protoHelp 返回编辑路由时该协议的说明，没有说明时为空
function protoHelp(p: string) {
  const key = `protoRoute.protoHelp.${p}`
  return te(key) ? t(key) : ''
}

// usesDomains 判断协议是否按域名匹配：TLS 看 SNI，HTTP 看 Host，Minecraft 看握手包中的服务器地址
function usesDomains(p: string) {
  return p === 'tls' || p === 'http' || p === 'minecraft'
}

// domainsPlaceholder 返回各协议域名输入框的提示
function domainsPlaceholder(p: string) {
  if (p === 'http') {
    return t('protoRoute.routeHostsPlaceholder')
  }
  if (p === 'minecraft') {
    return t('protoRoute.routeMinecraftPlaceholder')
  }
  return t('protoRoute.routeDomainsPlaceholder')
}

// routeTitle 是卡片上路由的名称：未命名时取第一个域名，再没有则用协议名
function routeTitle(rt: Route) {
  return rt.name || rt.domains?.[0] || protoLabel(rt.protocol)
}

// splitList 按换行、逗号、空格拆分文本，用于域名、ALPN 与地址列表
function splitList(text: string) {
  return text
    .split(/[\s,，]+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

// parseHeaders 把「名称: 匹配值」逐行解析为请求头条件；没有冒号的行原样提交，由服务端指出错误
function parseHeaders(text: string): HeaderMatch[] {
  return text
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
    .map((l) => {
      const i = l.indexOf(':')
      return i < 0 ? { name: l, value: '' } : { name: l.slice(0, i).trim(), value: l.slice(i + 1).trim() }
    })
}

function toRouteForm(rt?: Route): RouteForm {
  return {
    id: ++routeSeq,
    enabled: !rt?.disabled,
    name: rt?.name ?? '',
    protocol: rt?.protocol || 'tls',
    domainsText: (rt?.domains ?? []).join('\n'),
    alpnText: (rt?.alpn ?? []).join(', '),
    headersText: (rt?.headers ?? []).map((h) => `${h.name}: ${h.value}`).join('\n'),
    targetsText: (rt?.targetAddresses ?? []).join(', '),
    targetPort: rt?.targetPort || undefined,
    proxyProtocol: rt?.proxyProtocol ?? '',
    targetWeb: rt?.targetWeb ?? '',
    knock: rt?.knock ?? '',
  }
}

function addRoute() {
  routeForms.value.push(toRouteForm())
}

function moveRoute(i: number, delta: number) {
  const list = routeForms.value
  const [item] = list.splice(i, 1)
  list.splice(i + delta, 0, item)
}

function routeTargetText(r: Rule, rt: Route) {
  const port = rt.targetPort || r.listenPorts
  return rt.targetAddresses.map((a) => `${a.includes(':') ? `[${a}]` : a}:${port}`).join(' | ')
}

function listenText(r: Rule) {
  const host = r.listenAddress ? (r.listenAddress.includes(':') ? `[${r.listenAddress}]` : r.listenAddress) : '*'
  return `${host}:${r.listenPorts}`
}

// ruleStatus 计算规则的展示状态：停用的规则只显示“已停用”，不显示为异常
function ruleStatus(r: RuleView): { type: StatusType; text: string; title?: string } {
  if (moduleOff.value) {
    return { type: 'off', text: t('protoRoute.moduleOff') }
  }
  if (!r.enable) {
    return { type: 'off', text: t('protoRoute.statusOff') }
  }
  if (r.error) {
    return { type: 'error', text: r.error, title: r.error }
  }
  if (r.running) {
    return { type: 'running', text: t('common.running') }
  }
  return { type: 'warn', text: t('protoRoute.statusNotRunning') }
}

async function load() {
  try {
    rules.value = await api.get<RuleView[]>('/api/protoroute/rules')
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// 本机 Web 服务监听，可作为路由与默认目标（连接经进程内通道交付，见帮助文案）
interface WebListenerOpt {
  key: string
  name?: string
  port: number
  enable?: boolean
}
const webListeners = ref<WebListenerOpt[]>([])

async function loadWebListeners() {
  try {
    webListeners.value = (await api.get<WebListenerOpt[] | null>('/api/webservice/listeners')) ?? []
  } catch {
    // 未编入 Web 服务模块或未开启时没有可选项
    webListeners.value = []
  }
}

// webLabel 返回监听的显示名；停用的监听加上标注（选中它时连接会被断开）
function webLabel(l: WebListenerOpt) {
  const base = `${l.name || l.key} (:${l.port})`
  return l.enable === false ? `${base} ${t('protoRoute.targetWebDisabled')}` : base
}

// webName 返回监听 key 对应的显示名；监听已删除时显示 key 本身并标注不存在
function webName(key: string) {
  const l = webListeners.value.find((x) => x.key === key)
  return l ? webLabel(l) : `${key} ${t('protoRoute.targetWebMissing')}`
}

// webOptions 返回下拉选项；已保存的监听已不存在时仍保留它（标注不存在），便于看到并更换
function webOptions(cur?: string) {
  const opts = webListeners.value.map((l) => ({ key: l.key, label: webLabel(l) }))
  if (cur && !opts.some((o) => o.key === cur)) {
    opts.push({ key: cur, label: webName(cur) })
  }
  return opts
}

async function loadSettings() {
  settings.value = await api.get<Settings>('/api/protoroute/settings')
}

// openEditor 打开编辑框：copy 为 true 时以 row 为模板新建副本
function openEditor(row?: RuleView, copy = false) {
  if (row) {
    const { running: _r, error: _e, details: _d, stats: _s, firewall: _f, firewallFailed: _ff, ...rule } = row
    editing.value = JSON.parse(JSON.stringify(rule))
  } else {
    editing.value = emptyRule()
  }
  editing.value.sniffTimeout = editing.value.sniffTimeout || 0
  // 后端空名单返回 null，编辑时统一为数组
  editing.value.ipMode = editing.value.ipMode ?? ''
  editing.value.ipList = editing.value.ipList ?? []
  editing.value.ipSets = editing.value.ipSets ?? []
  editing.value.ipDenyList = editing.value.ipDenyList ?? []
  editing.value.ipDenySets = editing.value.ipDenySets ?? []
  editing.value.knock = editing.value.knock ?? ''
  targetsText.value = (editing.value.targetAddresses ?? []).join('\n')
  routeForms.value = (editing.value.routes ?? []).map(toRouteForm)
  // 新规则预置一条空路由
  if (!routeForms.value.length && !row) {
    addRoute()
  }
  copyFrom.value = null
  if (row && copy) {
    copyFrom.value = { key: row.key ?? '', name: row.name }
    editing.value.key = ''
    editing.value.name = uniqueName(row.name, rules.value.map((x) => x.name))
  }
  adv.reset()
  editorVisible.value = true
  formRef.value?.clearValidate()
}

async function save() {
  if (readonly.value || !(await validateForm(formRef.value, adv.reveal))) {
    return
  }
  editing.value.targetWeb = editing.value.targetWeb ?? ''
  editing.value.targetAddresses = editing.value.targetWeb
    ? []
    : targetsText.value
        .split(/[\n,]/)
        .map((s) => s.trim())
        .filter(Boolean)
  if (editing.value.targetWeb) {
    editing.value.targetPorts = ''
    editing.value.proxyProtocol = ''
  }
  editing.value.routes = routeForms.value.map((f) => ({
    name: f.name.trim(),
    disabled: !f.enabled,
    protocol: f.protocol,
    // 不按域名匹配的协议不提交域名与 ALPN，避免切换协议后残留的输入导致校验失败
    domains: usesDomains(f.protocol) ? splitList(f.domainsText) : [],
    alpn: f.protocol === 'tls' ? splitList(f.alpnText) : [],
    headers: f.protocol === 'http' ? parseHeaders(f.headersText) : [],
    // 敲门路由把报文交给端口敲门模块，不提交目标
    targetAddresses: f.protocol === 'spa' || f.targetWeb ? [] : splitList(f.targetsText),
    targetPort: f.protocol === 'spa' || f.targetWeb ? 0 : f.targetPort || 0,
    proxyProtocol: f.protocol === 'spa' || f.targetWeb ? '' : f.proxyProtocol,
    targetWeb: f.protocol === 'spa' ? '' : f.targetWeb,
    knock: f.protocol === 'spa' ? '' : f.knock,
  }))
  saving.value = true
  try {
    const { key, ...body } = editing.value
    if (key) {
      await api.put(`/api/protoroute/rules/${key}`, body)
    } else {
      await createItem('/api/protoroute/rules', body, copyFrom.value)
    }
    editorVisible.value = false
    ElMessage.success(t('common.saved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(row: RuleView, enable: boolean) {
  try {
    await api.put(`/api/protoroute/rules/${row.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// toggleRoute 在列表中直接启用或停用规则的第 i 条路由：以卡片上的规则为底提交整条规则，其他字段保持不变
async function toggleRoute(row: RuleView, i: number, enable: boolean) {
  const { key, running: _r, error: _e, details: _d, stats: _s, firewall: _f, firewallFailed: _ff, ...rule } = row
  const body: Rule = JSON.parse(JSON.stringify(rule))
  body.routes[i].disabled = !enable
  routeToggling.value = key ?? ''
  try {
    await api.put(`/api/protoroute/rules/${key}`, body)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    routeToggling.value = ''
  }
}

async function remove(row: RuleView) {
  try {
    await api.del(`/api/protoroute/rules/${row.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function openSettings() {
  await loadSettings()
  settingsForm.value = JSON.parse(JSON.stringify(settings.value))
  // 后端未设置时为 null，多选框需要数组
  if (settingsForm.value) {
    settingsForm.value.perSourceExempt ??= []
  }
  settingsVisible.value = true
}

async function saveSettings() {
  try {
    await api.put('/api/protoroute/settings', settingsForm.value)
    settingsVisible.value = false
    ElMessage.success(t('protoRoute.savedRestarted'))
    await Promise.all([loadSettings(), load()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// enableModule 在横幅中一键启用模块
async function enableModule() {
  if (!settings.value) {
    return
  }
  enabling.value = true
  try {
    await api.put('/api/protoroute/settings', { ...settings.value, enable: true })
    ElMessage.success(t('protoRoute.moduleEnabled'))
    await Promise.all([loadSettings(), load()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    enabling.value = false
  }
}

onMounted(() => {
  load()
  loadSettings()
  loadWebListeners()
  // 定时刷新连接数与流量
  polling.start()
})
</script>

<style scoped>
.fw-status {
  overflow-wrap: anywhere;
}
.fw-status.is-failed {
  color: var(--el-color-warning);
}
.detail {
  color: var(--el-color-warning);
}
.route-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
}
.route-name {
  font-weight: 500;
}
.route-meta {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
/* 停用的路由淡化显示，开关保持原样便于重新启用 */
.route-line.route-off > :not(.el-switch),
.route-card.route-off > :not(.route-head),
.route-card.route-off .route-head > :not(.el-switch) {
  opacity: 0.5;
}
.routes {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-4);
  width: 100%;
}
.route-card {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  padding: var(--g-space-4);
  border: 1px solid var(--el-border-color-lighter);
  border-left: 3px solid var(--el-color-primary-light-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-blank);
}
/* 相邻路由交替底色与左侧色条，便于在长列表中分辨每条路由的边界 */
.route-card:nth-child(even) {
  background: var(--el-fill-color-light);
  border-left-color: var(--el-color-success-light-5);
}
.route-index {
  flex-shrink: 0;
  min-width: 22px;
  height: 22px;
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-pill);
  background: var(--el-color-primary);
  color: var(--el-color-white);
  font-size: var(--g-fs-sm);
  font-weight: 600;
  line-height: 22px;
  text-align: center;
}
.route-head,
.route-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
}
.route-title,
.route-targets {
  flex: 1;
  min-width: 0;
}
.route-port {
  width: 110px;
}
.route-proxy {
  width: 120px;
}
.route-proto {
  width: 170px;
  flex-shrink: 0;
}
/* 窄屏时协议下拉与目标地址各占一行，名称、端口等放到下一行 */
@media (max-width: 767.98px) {
  .route-head,
  .route-row {
    flex-wrap: wrap;
  }
  /* 序号、开关与协议下拉占第一行；名称和操作按钮换到下一行，名称占去按钮以外的整行宽度，不会被挤成细条 */
  .route-proto {
    flex: 1 1 0;
    min-width: 150px;
  }
  /* 三个图标按钮在手机上各 40px 宽，加上间距共约 146px */
  .route-title {
    flex: 1 1 calc(100% - 150px);
  }
  .route-targets {
    flex-basis: 100%;
  }
}
.route-knock {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.route-knock-label {
  flex-shrink: 0;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
</style>
