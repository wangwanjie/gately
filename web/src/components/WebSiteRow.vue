<template>
  <!-- 站点列表的一行。信息层次：开关 → 域名（主）与名称、证书（次）→ 类型与后端 → 状态标签 → 请求统计 → 操作。
       拖动排序的事件、draggable 与放置位置的样式类由父组件直接绑定在根元素上 -->
  <div class="site" :class="{ 'is-off': !row.site.enable, 'is-grouped': grouped, 'is-compact': compact, 'is-sorting': sortMode }">
    <div class="site-switch">
      <el-checkbox v-if="selecting && !row.isDefault" :aria-label="t('groupSort.selectItem')" :model-value="selected" @change="(v: string | number | boolean) => emit('select', Boolean(v))" />
      <el-switch
        v-else-if="!selecting"
        :model-value="row.site.enable"
        :disabled="readonly"
        :aria-label="t('common.toggleItem', { name: row.site.name || row.site.domains?.[0] || '-' })"
        size="small"
        @change="(v: string | number | boolean) => emit('toggle', Boolean(v))"
      />
    </div>
    <div class="site-main">
      <div v-if="row.isDefault" class="site-domains">
        <el-tag size="small" type="warning">{{ t('web.defaultSite') }}</el-tag>
        <span class="meta">{{ t('web.unmatchedDomains') }}</span>
      </div>
      <!-- 具体域名可点击打开、悬停显示并可复制带协议与端口的完整地址；通配域名与排序模式（需要拖拽）显示纯文本 -->
      <div v-else class="site-domains domain-list mono">
        <template v-for="d in links" :key="d.domain">
          <UrlLink v-if="d.link && !selecting" :href="d.link.href" :text="d.domain" :copy-value="d.link.text" :title="d.link.text" />
          <span v-else>{{ d.domain }}</span>
        </template>
      </div>
      <div v-if="row.site.name" class="meta site-name">{{ row.site.name }}</div>
      <!-- HTTPS 站点的证书：匹配到的证书与剩余天数；缺证书、已过期或临近到期时醒目提示，并可带上域名去申请 -->
      <div v-if="cert" class="site-cert" :class="`is-${cert.kind}`" data-test="site-cert">
        <component :is="cert.kind === 'ok' ? ShieldCheck : ShieldAlert" :size="14" class="site-cert-icon" aria-hidden="true" />
        <span class="site-cert-text" :title="certTitle">{{ certText }}</span>
        <el-button v-if="cert.kind !== 'ok' && !selecting && !readonly" link type="primary" size="small" class="site-cert-action" @click="requestCert(cert)">
          {{ cert.kind === 'missing' ? t('web.certRequest') : t('web.certView') }}
        </el-button>
      </div>
    </div>
    <div class="site-target">
      <el-tag size="small" effect="plain">{{ siteTypeText(row.site.type, t) }}</el-tag>
      <span class="mono target">{{ summary }}</span>
    </div>
    <!-- 状态标签：先放需要处理的（停用、后端不可用），再放认证与访问控制，最后是连接选项 -->
    <div class="site-opts">
      <StatusBadge v-if="!row.site.enable" type="off" :text="t('web.statusOff')" />
      <el-tag v-if="down > 0" size="small" type="danger" :title="t('ux3.downNowTip')" data-test="site-down-tag">{{ t('ux3.downNow', { count: down }) }}</el-tag>
      <el-tag v-if="row.site.webAuth" size="small" type="warning">{{ t('web.webAuthTag') }}</el-tag>
      <el-tag v-else-if="row.site.basicAuth" size="small" type="warning">{{ t('web.basicAuthTag') }}</el-tag>
      <el-tag v-else-if="row.site.forwardAuth?.url" size="small" type="warning">{{ t('web.forwardAuthTag') }}</el-tag>
      <el-tag v-if="row.site.waf && wafAvailable" size="small" :type="wafKnown ? 'danger' : 'info'">WAF{{ wafKnown ? '' : t('web.wafMissingSuffix') }}</el-tag>
      <el-tag v-if="row.site.ipMode" size="small" type="info">{{ row.site.ipMode === 'whitelist' ? t('web.whitelist') : t('web.blacklist') }}</el-tag>
      <el-tag v-if="row.site.ipDenyList?.length || row.site.ipDenySets?.length" size="small" type="info">{{ t('web.ipDenyTag') }}</el-tag>
      <el-tag v-if="row.site.knock" size="small" type="info" data-test="site-knock-tag">{{ t('siteKnock.admissionTag') }}</el-tag>
      <el-tag v-if="row.site.knockGrant?.rule" size="small" type="success" data-test="site-knock-grant-tag">{{ t('siteKnock.grantTag') }}</el-tag>
      <el-tag v-if="row.site.locations?.length" size="small" type="info">{{ t('web.locationsTag', { count: row.site.locations.length }) }}</el-tag>
      <el-tag v-if="row.site.userRoutes?.length" size="small" type="info">{{ t('web.userRoutesTag', { count: row.site.userRoutes.length }) }}</el-tag>
      <el-tag v-if="row.site.sendProxyProtocol" size="small" type="info">PROXY v2</el-tag>
      <el-tag v-if="row.site.upstreamH2c" size="small" type="info">h2c</el-tag>
      <el-tag v-if="row.site.upstreamProxy" size="small" type="info" data-test="site-proxy-tag">{{ t('web.upstreamProxyTag') }}</el-tag>
      <el-tag v-if="row.site.insecureSkipVerify" size="small" type="info">{{ t('web.skipVerifyTag') }}</el-tag>
    </div>
    <!-- 手机上没有统计（监听未运行）时不占一行 -->
    <div v-if="stat || !isMobile" class="site-stats">
      <WebSiteStats :stat="stat" />
    </div>
    <div v-if="sortMode" class="site-actions">
      <template v-if="!row.isDefault">
        <GripVertical v-if="!isMobile" :size="16" class="grip" aria-hidden="true" />
        <el-button text size="small" :icon="ChevronUp" :disabled="!canUp" :aria-label="t('groupSort.moveUp')" :title="t('groupSort.moveUp')" @click="emit('move', -1)" />
        <el-button text size="small" :icon="ChevronDown" :disabled="!canDown" :aria-label="t('groupSort.moveDown')" :title="t('groupSort.moveDown')" @click="emit('move', 1)" />
      </template>
      <span v-else class="meta">{{ t('web.defaultSiteLast') }}</span>
    </div>
    <div v-else-if="!batchMode" class="site-actions">
      <WebSiteActions
        :running="listener.running"
        :site-enabled="row.site.enable"
        :is-default="row.isDefault"
        :readonly="readonly"
        @stats="emit('action', 'stats')"
        @conns="emit('action', 'conns')"
        @diagnose="emit('action', 'diagnose')"
        @logs="emit('action', 'logs')"
        @edit="emit('action', 'edit')"
        @copy="emit('action', 'copy')"
        @remove="emit('action', 'remove')"
        @reset="emit('action', 'reset')"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { ChevronDown, ChevronUp, GripVertical, ShieldAlert, ShieldCheck } from 'lucide-vue-next'
import UrlLink from './UrlLink.vue'
import StatusBadge from './StatusBadge.vue'
import WebSiteStats from './WebSiteStats.vue'
import WebSiteActions from './WebSiteActions.vue'
import { forwardedEntry, siteLink, type ForwardSource } from '../siteUrl'
import { certRequestDomains, siteCertState, type SiteCertState } from '../siteCert'
import { siteSummary, siteTypeText, statKey, type ListenerView, type SiteRow } from '../webSite'

// SiteRowAction 为行内与「更多」菜单的操作，由父组件打开对应弹窗或执行
export type SiteRowAction = 'stats' | 'conns' | 'diagnose' | 'logs' | 'edit' | 'copy' | 'remove' | 'reset'

const props = defineProps<{
  listener: ListenerView
  row: SiteRow
  // 列表状态：多选（排序或批量）、排序、批量、紧凑视图、手机、只读
  selecting?: boolean
  sortMode?: boolean
  batchMode?: boolean
  compact?: boolean
  isMobile?: boolean
  readonly?: boolean
  // selected 为批量或排序模式下本行是否选中；grouped 为本行属于某个分组（缩进显示）
  selected?: boolean
  grouped?: boolean
  canUp?: boolean
  canDown?: boolean
  // forwardSources 用于推算经协议分流、端口转发进入时链接中的端口；panelOptions 把面板 key 换成名称
  forwardSources: ForwardSource[]
  panelOptions: { key?: string; name: string }[]
  wafInstances: { key: string; name: string }[]
  wafAvailable?: boolean
}>()
const emit = defineEmits<{ toggle: [enable: boolean]; select: [selected: boolean]; move: [d: number]; action: [action: SiteRowAction] }>()
const { t } = useI18n()
const router = useRouter()

// links 为站点各域名及其访问地址，不能拼成具体地址的域名（如 *.example.com）link 为 null。
// 未手动填写访问端口时，若有协议分流或端口转发把该域名的连接转到这个监听，用转发的入口端口生成链接
const links = computed(() => {
  const l = props.listener
  return (props.row.site.domains ?? []).map((domain) => {
    const entry = l.accessPort ? null : forwardedEntry(l, domain, props.forwardSources)
    return { domain, link: siteLink(domain, entry ? { ...l, accessPort: entry.port } : l) }
  })
})

const summary = computed(() => siteSummary(props.row.site, (key) => props.panelOptions.find((p) => p.key === key)?.name))
const stat = computed(() => {
  const k = statKey(props.row)
  return k ? props.listener.stats?.[k] : undefined
})
// down 为站点中当前不可用的后端数量（健康检查的实时结果）
const down = computed(() => (props.listener.upstreams?.[statKey(props.row)] ?? []).filter((u) => !u.healthy).length)
const wafKnown = computed(() => props.wafInstances.some((w) => w.key === props.row.site.waf))

// cert 为 HTTPS 站点的证书状态；HTTP 监听、默认站点与没有可检查域名的站点为 null（不显示）
const cert = computed<SiteCertState | null>(() => {
  const { listener: l, row } = props
  if (!l.tls || row.isDefault || !row.site.key) {
    return null
  }
  return siteCertState(l.siteCerts?.[row.site.key], Date.now())
})

const certText = computed(() => {
  const st = cert.value
  if (!st) {
    return ''
  }
  switch (st.kind) {
    case 'missing':
      return t('web.certMissing', { domains: st.missing.join(', ') })
    case 'expired':
      return t('web.certExpired')
    case 'expiring':
      return t('web.certExpiring', { days: Math.max(0, st.days ?? 0) })
  }
  return st.days === null ? t('web.certOkNoDate') : t('web.certOk', { days: st.days })
})

// certTitle 为悬停提示：逐个域名列出匹配到的证书
const certTitle = computed(() => (props.listener.siteCerts?.[props.row.site.key ?? ''] ?? []).map((c) => `${c.domain} → ${c.name || t('web.certNone')}`).join('\n'))

// requestCert 缺证书时带上缺少的域名打开证书页的新增表单；过期或临近到期时打开证书页查看
function requestCert(st: SiteCertState) {
  if (st.kind === 'missing') {
    router.push({ name: 'ssl', query: { add: certRequestDomains(st).join(',') } })
  } else {
    router.push({ name: 'ssl', query: st.names.length ? { q: st.names[0] } : {} })
  }
}
</script>

<style scoped>
.site {
  display: grid;
  /* 域名与后端列占主要宽度；统计列按内容宽度（最多 160px），操作列按按钮宽度 */
  grid-template-columns: 40px minmax(0, 2fr) minmax(0, 1.7fr) minmax(0, 1.2fr) fit-content(160px) auto;
  gap: var(--g-space-3) var(--g-space-5);
  align-items: center;
  padding: var(--g-space-3) var(--g-space-3) var(--g-space-3) var(--g-space-5);
  font-size: var(--g-fs-md);
}
.site.is-sorting[draggable='true'] {
  cursor: grab;
}
.site.is-off .site-main,
.site.is-off .site-target,
.site.is-off .site-stats {
  opacity: 0.55;
}
.site-main,
.site-target {
  min-width: 0;
}
/* 域名是一行里最重要的信息：正文色、加粗；名称与证书用次要色小字 */
.site-domains {
  font-weight: 500;
  color: var(--el-text-color-primary);
  /* 只在一行放不下时才断开长域名，不在任意字符处拆行 */
  overflow-wrap: anywhere;
}
.site-domains .meta {
  font-weight: 400;
  margin-left: var(--g-space-1);
}
.site-name {
  margin-top: var(--g-space-0);
}
/* 图标与说明同行，长说明在文字内换行，不把整段挤到图标下一行 */
.site-cert {
  display: flex;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: var(--g-space-0) var(--g-space-2);
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  line-height: var(--g-lh-base);
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.site-cert-icon {
  flex-shrink: 0;
  margin-top: var(--g-space-0);
  color: var(--el-color-success);
}
.site-cert.is-missing,
.site-cert.is-expired {
  font-weight: 500;
  color: var(--g-text-danger, var(--el-color-danger));
}
.site-cert.is-expiring {
  color: var(--g-text-warning, var(--el-color-warning));
}
.site-cert.is-missing .site-cert-icon,
.site-cert.is-expired .site-cert-icon {
  color: var(--g-text-danger, var(--el-color-danger));
}
.site-cert.is-expiring .site-cert-icon {
  color: var(--g-text-warning, var(--el-color-warning));
}
.site-cert-text {
  flex: 1 1 0;
  min-width: 0;
}
.site-cert-action {
  height: auto;
  padding: 0;
  font-size: var(--g-fs-sm);
}
.domain-list {
  display: flex;
  flex-wrap: wrap;
  gap: 0 var(--g-space-3);
}
.target {
  margin-left: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.site-opts {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1);
}
.site-stats {
  min-width: 0;
  font-size: var(--g-fs-sm);
  white-space: nowrap;
  /* 列宽不足时省略，避免与右侧操作按钮重叠 */
  overflow: hidden;
  text-overflow: ellipsis;
}
.site-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
}
.site-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}
.grip {
  color: var(--el-text-color-secondary);
  cursor: grab;
}
/* 紧凑视图：站点行压成单行，域名与说明同行，超长内容省略（仅桌面宽度） */
@media (min-width: 768px) {
  .site.is-compact {
    grid-template-columns: 40px minmax(0, 2.2fr) minmax(0, 1.6fr) minmax(0, 1fr) fit-content(160px) auto;
    gap: var(--g-space-1) var(--g-space-5);
    padding: var(--g-space-0) var(--g-space-3) var(--g-space-0) var(--g-space-5);
    font-size: var(--g-fs-sm);
  }
  .site.is-compact .site-main {
    display: flex;
    align-items: center;
    gap: var(--g-space-3);
  }
  .site.is-compact .site-domains,
  .site.is-compact .site-main .meta,
  .site.is-compact .site-target {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    word-break: normal;
  }
  /* 域名优先完整显示，名称说明只占剩余空间 */
  .site.is-compact .site-main .site-domains {
    flex: 0 1 auto;
  }
  .site.is-compact .domain-list {
    flex-wrap: nowrap;
  }
  .site.is-compact .site-main .meta {
    flex: 1 1 0;
  }
  .site.is-compact .site-name {
    margin-top: 0;
  }
  .site.is-compact .site-opts {
    flex-wrap: nowrap;
    overflow: hidden;
  }
  .site.is-compact .site-opts :deep(.el-tag) {
    flex-shrink: 0;
  }
}
@media (min-width: 768px) and (max-width: 1439.98px) {
  .site,
  .site.is-compact {
    grid-template-columns: 40px minmax(0, 1.8fr) minmax(0, 1.6fr) minmax(0, 1.2fr) fit-content(130px) auto;
  }
}
/* 更窄时改为上下排列：第一行开关、域名与操作按钮，目标、选项与统计放在下面 */
@media (min-width: 768px) and (max-width: 1199.98px) {
  .site,
  .site.is-compact {
    grid-template-columns: auto minmax(0, 1fr) auto;
  }
  .site-switch {
    grid-row: 1;
    grid-column: 1;
  }
  .site-main {
    grid-row: 1;
    grid-column: 2;
  }
  .site-actions {
    grid-row: 1;
    grid-column: 3;
  }
  .site-target,
  .site-opts,
  .site-stats {
    grid-column: 2 / 4;
  }
  .site-opts:empty {
    display: none;
  }
}
/* 手机：第一行开关与域名，目标、标签、统计依次在下，操作按钮单独占最后一行靠右 */
@media (max-width: 767.98px) {
  .site {
    grid-template-columns: auto minmax(0, 1fr);
    padding: var(--g-space-4);
  }
  .site-switch {
    grid-row: 1;
    grid-column: 1;
  }
  .site-main {
    grid-row: 1;
    grid-column: 2;
  }
  .site-actions {
    grid-row: auto;
    grid-column: 1 / 3;
    justify-content: flex-end;
  }
  .site-target,
  .site-opts,
  .site-stats {
    grid-column: 2 / 3;
  }
  .site-opts:empty {
    display: none;
  }
}
</style>
