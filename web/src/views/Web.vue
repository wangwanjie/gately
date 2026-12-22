<template>
  <div>
    <!-- dialogOnly 时只提供监听与站点的编辑弹窗，供网络拓扑页原地编辑，不渲染页面本身 -->
    <template v-if="!dialogOnly">
    <PageHeader :title="t('web.title')" doc="modules/web" :desc="t('web.desc')" :icon="Server">
      <!-- 网络拓扑已在上方页签中，页头不再重复放按钮，保证桌面端页头一行放得下 -->
      <el-button v-if="listeners.length && !selecting && !siteFiltering && !isMobile" :icon="allListenersCollapsed ? ChevronsUpDown : ChevronsDownUp" @click="setAll(listeners.map((l) => l.key), !allListenersCollapsed)">
        {{ allListenersCollapsed ? t('common.expandAll') : t('common.collapseAll') }}
      </el-button>
      <el-input
        v-if="hasSites && !sortMode"
        v-model="filterText"
        class="site-filter"
        clearable
        :prefix-icon="Search"
        :placeholder="t('web.filterPlaceholder')"
      />
      <CompactToggle v-if="!isMobile" v-model="compact" />
      <ListModes v-if="!readonly && (canSort || selecting)" :state="sel" :batch="allSiteIds.length > 0" :sort="canSort" :busy="busy" />
      <template v-if="!selecting">
        <template v-if="!isMobile">
          <el-button :icon="RouteIcon" data-testid="route-match" @click="routeMatch?.open()">{{ t('explain.route.button') }}</el-button>
          <template v-if="!readonly">
            <el-button :icon="FileInput" @click="nginxImport?.open()">{{ t('web.importNginx') }}</el-button>
            <el-button :icon="SlidersHorizontal" @click="openSettings">{{ t('web.globalSettings') }}</el-button>
            <el-button :icon="Plus" @click="openListener()">{{ t('web.addListener') }}</el-button>
          </template>
        </template>
        <el-button v-if="!readonly" type="primary" :icon="WandSparkles" data-testid="quick-site" @click="quickSite?.open()">{{ t('quickSite.button') }}</el-button>
        <!-- 手机上次要操作收进「更多」，首屏留给站点列表；只读时菜单只保留查看类操作 -->
        <WebToolbarMore v-if="isMobile" :readonly="readonly" :can-collapse="listeners.length > 0 && !siteFiltering" :all-collapsed="allListenersCollapsed" @command="onToolbarMore" />
      </template>
    </PageHeader>

    <ModuleBanner v-if="moduleOff && !readonly" :title="t('web.moduleOffTitle')" :desc="t('web.moduleOffDesc')" :loading="enabling" @enable="enableModule" />

    <SortToolbar
      v-if="selecting"
      :batching="batchMode"
      :page-count="batchMode ? pageIds.length : undefined"
      :page-selected="batchMode && pageIds.every(sel.isSelected)"
      :selected-count="sel.selected.value.size"
      :off-page-count="batchMode ? offPageSelected : 0"
      :total="scopeIds.length"
      :groups="allGroupNames"
      :busy="busy"
      :batch="{ enable: true, remove: true }"
      @select-page="sel.setSelected(pageIds, true)"
      @select-all="sel.setSelected(scopeIds, true)"
      @clear="sel.clearSelection()"
      @set-group="setGroupSelected"
      @enable="(v: boolean) => batchEnable(v)"
      @remove="batchRemove"
    >
      <el-button size="small" :icon="Globe" :disabled="!sel.selected.value.size || busy" @click="openBatch('domains')">{{ t('webBatch.domains') }}</el-button>
      <el-button size="small" :icon="ListChecks" :disabled="!sel.selected.value.size || busy" @click="openBatch('options')">{{ t('webBatch.options') }}</el-button>
      <el-button v-if="listeners.length > 1" size="small" :icon="ArrowRightLeft" :disabled="!sel.selected.value.size || busy" @click="openBatch('move')">{{ t('webBatch.move') }}</el-button>
    </SortToolbar>
    <WebBatch ref="batchDialog" :selection-current="selectionCurrent" :waf-instances="wafInstances" :listeners="moveListeners" @done="load" />

    <div v-loading="loading" class="card-list">
      <LoadError v-if="loadError && listeners.length" bar :error="loadError" @retry="load" />
      <LoadError v-if="!loading && loadError && !listeners.length" :error="loadError" @retry="load" />
      <el-empty v-else-if="!loading && !listeners.length" :description="t('web.empty')">
        <!-- 空状态：一步建好监听与站点 -->
        <div class="empty-hint">{{ t('quickSite.emptyHint') }}</div>
        <el-button v-if="!readonly" type="primary" :icon="WandSparkles" data-testid="quick-site-empty" @click="quickSite?.open()">{{ t('quickSite.button') }}</el-button>
      </el-empty>
      <EntityCard
        v-for="(l, li) in listeners"
        :key="l.key"
        :off="!l.enable || moduleOff"
        :collapsible="!selecting && !siteFiltering"
        :collapsed="isCollapsed(l.key) && !siteFiltering && !selecting"
        :collapsed-hint="t('web.sitesCollapsed', { count: siteRows(l).length })"
        @update:collapsed="(v: boolean) => setCollapsed(l.key, v)"
      >
        <template v-if="!selecting" #lead>
          <el-switch :model-value="l.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: l.name || '-' })" @change="(v: string | number | boolean) => toggleListener(l, Boolean(v))" />
        </template>
        <template #title>
          <span>{{ l.name || t('web.unnamedListener') }}</span>
          <span class="tags">
            <el-tag size="small" effect="plain" class="mono">{{ l.tls ? 'https' : 'http' }}://{{ hostPort(l) }}</el-tag>
            <el-tag v-if="listenerNetworkText(l)" size="small" type="info">{{ listenerNetworkText(l) }}</el-tag>
            <el-tag v-if="l.tls && l.plainHttp" size="small" type="info">{{ plainHttpText(l.plainHttp) }}</el-tag>
            <el-tag v-if="l.httpPort" size="small" type="info" class="mono" :title="t('web.httpPort')">{{ httpPortText(l) }}</el-tag>
            <el-tag v-if="l.acceptProxyProtocol" size="small" type="info">{{ t('web.acceptProxyTag') }}</el-tag>
            <el-tag v-if="l.autoFirewall" size="small" :type="l.firewallFailed ? 'warning' : 'info'">{{ t('common.firewallTag') }}</el-tag>
            <el-tag v-if="l.accessScheme || l.accessPort" size="small" type="info" class="mono" :title="t('web.accessAddr')">{{ t('web.accessAddrTag', { scheme: accessScheme(l), port: accessPort(l) }) }}</el-tag>
            <el-tag v-else-if="listenerEntry(l)" size="small" type="info" class="mono" :title="entryText(listenerEntry(l)!)">{{ t('web.accessAddrTag', { scheme: accessScheme(l), port: listenerEntry(l)!.port }) }}</el-tag>
          </span>
        </template>
        <template v-if="l.remark" #sub>{{ l.remark }}</template>
        <template #status>
          <StatusBadge v-bind="listenerStatus(l)" />
        </template>
        <template #extra>
          <!-- 自动放行防火墙的结果：放行失败（如没有权限）时用警告色 -->
          <div v-if="l.enable && l.autoFirewall && l.firewall" class="meta fw-status" :class="{ 'is-failed': l.firewallFailed }">{{ l.firewall }}</div>
          <div class="sites" :class="{ 'is-compact': compact, 'is-sorting': sortMode }">
            <template v-for="item in visibleItems(l)" :key="item.id">
            <GroupHeader
              v-if="item.kind === 'group'"
              :name="item.name"
              :count-text="t('web.groupCount', { count: item.count })"
              :collapsed="item.collapsed"
              :sorting="sortMode"
              :batching="batchMode"
              :batch-count="item.ids.length"
              :can-up="item.canUp"
              :can-down="item.canDown"
              :checked="item.checked"
              :indeterminate="item.indeterminate"
              :class="sel.dropClass(item.id)"
              @toggle="toggleGroup(l, item.name)"
              @rename="renameGroup(l, item.name)"
              @up="moveGroup(l, item.index, -1)"
              @down="moveGroup(l, item.index, 1)"
              @check="(v: boolean) => sel.setSelected(item.ids, v)"
              @dragover.prevent="sel.dragOver(item.id, $event, false)"
              @dragleave="sel.dragLeave(item.id)"
              @drop.prevent="onDrop(l)"
            />
            <div
              v-else
              class="site"
              :class="[{ 'is-off': !item.item.site.enable, 'is-grouped': item.grouped }, item.item.isDefault ? {} : sel.dropClass(item.id)]"
              :draggable="sortMode && !isMobile && !item.item.isDefault"
              @dragstart="onDragStart(l, item.id, $event)"
              @dragover.prevent="!item.item.isDefault && sel.dragOver(item.id, $event)"
              @dragleave="sel.dragLeave(item.id)"
              @drop.prevent="onDrop(l)"
              @dragend="onDragEnd"
            >
              <div class="site-switch">
                <el-checkbox
                  v-if="selecting && !item.item.isDefault"
                  :aria-label="t('groupSort.selectItem')"
                  :model-value="sel.isSelected(item.id)"
                  @change="(v: string | number | boolean) => sel.setSelected([item.id], Boolean(v))"
                />
                <el-switch v-else-if="!selecting" :model-value="item.item.site.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: item.item.site.name || item.item.site.domains?.[0] || '-' })" size="small" @change="(v: string | number | boolean) => toggleSite(l, item.item, Boolean(v))" />
              </div>
              <div class="site-main">
                <div v-if="item.item.isDefault" class="site-domains"><el-tag size="small" type="warning">{{ t('web.defaultSite') }}</el-tag> <span class="meta">{{ t('web.unmatchedDomains') }}</span></div>
                <!-- 具体域名可点击打开、悬停显示并可复制带协议与端口的完整地址；通配域名与排序模式（需要拖拽）显示纯文本 -->
                <div v-else class="site-domains domain-list mono">
                  <template v-for="d in domainLinks(l, item.item.site)" :key="d.domain">
                    <UrlLink v-if="d.link && !selecting" :href="d.link.href" :text="d.domain" :copy-value="d.link.text" :title="d.link.text" />
                    <span v-else>{{ d.domain }}</span>
                  </template>
                </div>
                <div v-if="item.item.site.name" class="meta">{{ item.item.site.name }}</div>
                <!-- HTTPS 站点的证书：匹配到的证书与剩余天数；缺证书、已过期或临近到期时醒目提示，并可带上域名去申请 -->
                <div v-if="certState(l, item.item)" class="site-cert" :class="`is-${certState(l, item.item)!.kind}`" data-test="site-cert">
                  <component :is="certState(l, item.item)!.kind === 'ok' ? ShieldCheck : ShieldAlert" :size="14" class="site-cert-icon" aria-hidden="true" />
                  <span :title="certTitle(l, item.item)">{{ certText(certState(l, item.item)!) }}</span>
                  <el-button
                    v-if="certState(l, item.item)!.kind !== 'ok' && !selecting && !readonly"
                    link
                    type="primary"
                    size="small"
                    class="site-cert-action"
                    @click="requestCert(certState(l, item.item)!)"
                  >
                    {{ certState(l, item.item)!.kind === 'missing' ? t('web.certRequest') : t('web.certView') }}
                  </el-button>
                </div>
              </div>
              <div class="site-target">
                <el-tag size="small" effect="plain">{{ typeText(item.item.site.type) }}</el-tag>
                <span class="mono target">{{ summary(item.item.site) }}</span>
              </div>
              <div class="site-opts">
                <StatusBadge v-if="!item.item.site.enable" type="off" :text="t('web.statusOff')" />
                <el-tag v-if="item.item.site.webAuth" size="small" type="warning">{{ t('web.webAuthTag') }}</el-tag>
                <el-tag v-else-if="item.item.site.basicAuth" size="small" type="warning">{{ t('web.basicAuthTag') }}</el-tag>
                <el-tag v-else-if="item.item.site.forwardAuth?.url" size="small" type="warning">{{ t('web.forwardAuthTag') }}</el-tag>
                <el-tag v-if="item.item.site.locations?.length" size="small" type="info">{{ t('web.locationsTag', { count: item.item.site.locations.length }) }}</el-tag>
                <el-tag v-if="item.item.site.userRoutes?.length" size="small" type="info">{{ t('web.userRoutesTag', { count: item.item.site.userRoutes.length }) }}</el-tag>
                <el-tag v-if="item.item.site.ipMode" size="small" type="info">{{ item.item.site.ipMode === 'whitelist' ? t('web.whitelist') : t('web.blacklist') }}</el-tag>
                <el-tag v-if="item.item.site.ipDenyList?.length || item.item.site.ipDenySets?.length" size="small" type="info">{{ t('web.ipDenyTag') }}</el-tag>
                <el-tag v-if="item.item.site.knock" size="small" type="info" data-test="site-knock-tag">{{ t('siteKnock.admissionTag') }}</el-tag>
                <el-tag v-if="item.item.site.knockGrant?.rule" size="small" type="success" data-test="site-knock-grant-tag">{{ t('siteKnock.grantTag') }}</el-tag>
                <el-tag v-if="item.item.site.sendProxyProtocol" size="small" type="info">PROXY v2</el-tag>
                <el-tag v-if="item.item.site.upstreamH2c" size="small" type="info">h2c</el-tag>
                <el-tag v-if="item.item.site.upstreamProxy" size="small" type="info" data-test="site-proxy-tag">{{ t('web.upstreamProxyTag') }}</el-tag>
                <el-tag v-if="downCount(l, item.item) > 0" size="small" type="danger" :title="t('ux3.downNowTip')" data-test="site-down-tag">{{ t('ux3.downNow', { count: downCount(l, item.item) }) }}</el-tag>
                <el-tag v-if="item.item.site.insecureSkipVerify" size="small" type="info">{{ t('web.skipVerifyTag') }}</el-tag>
                <el-tag v-if="item.item.site.waf && wafAvailable" size="small" :type="wafInstances.some((w) => w.key === item.item.site.waf) ? 'danger' : 'info'">
                  WAF{{ wafInstances.some((w) => w.key === item.item.site.waf) ? '' : t('web.wafMissingSuffix') }}
                </el-tag>
              </div>
              <div class="site-stats">
                <WebSiteStats :stat="siteStat(l, item.item)" />
              </div>
              <div v-if="sortMode" class="site-actions">
                <template v-if="!item.item.isDefault">
                  <GripVertical v-if="!isMobile" :size="16" class="grip" />
                  <el-button text size="small" :icon="ChevronUp" :disabled="!item.canUp" :aria-label="t('groupSort.moveUp')" :title="t('groupSort.moveUp')" @click="moveSite(l, item.id, -1)" />
                  <el-button text size="small" :icon="ChevronDown" :disabled="!item.canDown" :aria-label="t('groupSort.moveDown')" :title="t('groupSort.moveDown')" @click="moveSite(l, item.id, 1)" />
                </template>
                <span v-else class="meta">{{ t('web.defaultSiteLast') }}</span>
              </div>
              <div v-else-if="!batchMode" class="site-actions">
                <WebSiteActions
                  :running="l.running"
                  :is-default="item.item.isDefault"
                  :readonly="readonly"
                  @stats="openStats(l, item.item)"
                  @conns="openConns(l, item.item)"
                  @diagnose="openDiagnose(l, item.item)"
                  @logs="openLogs(l, item.item)"
                  @edit="openSite(l, item.item)"
                  @copy="openSite(l, item.item, true)"
                  @remove="removeSite(l, item.item)"
                  @reset="resetDefaultSite(l)"
                />
              </div>
            </div>
            </template>
            <!-- 拖动其他监听的站点时，没有普通站点的监听显示放置区，放下即移入该监听 -->
            <div
              v-if="sortMode && dragFrom && dragFrom !== l.key && !(l.sites ?? []).length"
              class="drop-zone"
              :class="{ 'is-over': sel.over.value?.id === `${l.key}/g:` }"
              @dragover.prevent="sel.dragOver(`${l.key}/g:`, $event, false)"
              @dragleave="sel.dragLeave(`${l.key}/g:`)"
              @drop.prevent="onDrop(l)"
            >
              {{ t('web.dropHere') }}
            </div>
            <ListPager v-if="!sortMode && sitePager(l.key).paginated.value" :pager="sitePager(l.key)" class="site-pager" />
            <div v-if="!siteRows(l).length" class="meta empty-sites">{{ t('web.noSites') }}</div>
            <div v-else-if="!displayItems(l).length" class="meta empty-sites">{{ t('web.noMatchedSites') }}</div>
          </div>
        </template>
        <template v-if="sortMode" #actions>
          <el-button text size="small" :icon="ChevronUp" :disabled="li === 0" @click="moveListener(li, -1)">{{ t('groupSort.moveUp') }}</el-button>
          <el-button text size="small" :icon="ChevronDown" :disabled="li === listeners.length - 1" @click="moveListener(li, 1)">{{ t('groupSort.moveDown') }}</el-button>
        </template>
        <template v-else-if="!batchMode" #actions>
          <el-button v-if="readonly" text size="small" :icon="Eye" @click="openListener(l)">{{ t('viewState.viewListener') }}</el-button>
          <template v-else>
          <el-button text size="small" type="primary" :icon="Plus" @click="openSite(l)">{{ t('web.addSite') }}</el-button>
          <!-- 默认站点未配置时不在站点列表中显示，这里提供配置入口 -->
          <el-button v-if="!hasDefaultRow(l)" text size="small" :icon="Shield" @click="openDefaultSite(l)">{{ t('web.setDefaultSite') }}</el-button>
          <el-button text size="small" :icon="Pencil" @click="openListener(l)">{{ t('web.editListener') }}</el-button>
          <el-button text size="small" :icon="CopyPlus" @click="openListener(l, true)">{{ t('web.copyListener') }}</el-button>
          <!-- 规则的存储与执行都在入侵防护，这里只是带上监听跳过去创建 -->
          <el-button text size="small" :icon="ShieldBan" :title="t('web.probeRuleHelp')" @click="router.push({ name: 'guard', query: { webProbe: l.key } })">{{ t('web.probeRule') }}</el-button>
          <!-- 删除确认由 removeListener 的影响确认弹窗负责，文案带上名称与站点数 -->
          <el-button text size="small" type="danger" :icon="Trash2" @click="removeListener(l)">{{ t('common.delete') }}</el-button>
          </template>
        </template>
      </EntityCard>
    </div>

    <LogCard url="/api/webservice/logs" :clearable="!readonly" />
    <SiteStats ref="statsDialog" />
    <SiteDiagnose ref="diagDialog" @edit-site="(lk, sk) => withRow(lk, sk, openSite)" @edit-listener="(lk) => void editListenerByKey(lk)" />
    <SiteConns ref="connsDialog" @changed="load" />
    <SiteLogDialog ref="logsDialog" />
    </template>

    <el-dialog v-model="listenerVisible" :title="readonly ? t('viewState.viewListener') : editingListener.key ? t('web.editListener') : t('web.addListener')" width="560px" :fullscreen="isMobile" :before-close="listenerGuard.beforeClose">
      <CopyHint :from="copyListenerFrom" />
      <el-alert v-if="!editingListener.key && !copyListenerFrom" :title="t('web.newListenerHint')" type="info" :closable="false" show-icon class="listener-hint" />
      <el-form ref="listenerForm" :model="editingListener" :rules="listenerRules" label-width="130px" :label-position="labelPosition" :disabled="readonly">
        <el-form-item :label="t('common.name')"><el-input v-model="editingListener.name" /></el-form-item>
        <el-form-item :label="t('web.listenIp')"><el-input v-model="editingListener.listenIp" :placeholder="t('web.listenIpPlaceholder')" /></el-form-item>
        <el-form-item :label="t('web.port')" prop="port" required><el-input-number v-model="editingListener.port" :min="1" :max="65535" /></el-form-item>
        <el-form-item label="HTTPS">
          <el-switch v-model="editingListener.tls" />
          <span class="help">{{ t('web.tlsHelp') }}</span>
        </el-form-item>
        <el-form-item :label="t('common.enable')"><el-switch v-model="editingListener.enable" /></el-form-item>
        <!-- 常用的是地址、端口与 HTTPS，其余收在「高级设置」里；打开已有监听时有改动的高级项会自动展开 -->
        <AdvancedToggle v-model="listenerAdv" :count="listenerAdvCount" />
        <div v-show="listenerAdv">
          <el-form-item :label="t('web.network')">
            <el-radio-group v-model="editingListener.network">
              <el-radio-button value="tcp">{{ t('web.networkDual') }}</el-radio-button>
              <el-radio-button value="tcp4">{{ t('web.networkIpv4') }}</el-radio-button>
              <el-radio-button value="tcp6">{{ t('web.networkIpv6') }}</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <!-- 额外的明文 HTTP 端口：与主端口共用全部站点，HTTPS 监听常用它再开一个 80 -->
          <el-form-item :label="t('web.httpPort')">
            <div class="access-row">
              <el-input-number v-model="httpPortInput" :min="1" :max="65535" :placeholder="t('web.httpPortOff')" controls-position="right" class="w-160" />
              <el-radio-group v-if="editingListener.tls && editingListener.httpPort" v-model="editingListener.httpPortMode">
                <el-radio-button value="redirect">{{ t('web.plainHttpRedirect') }}</el-radio-button>
                <el-radio-button value="serve">{{ t('web.plainHttpServe') }}</el-radio-button>
              </el-radio-group>
            </div>
            <div class="form-help">{{ editingListener.tls ? t('web.httpPortHelp') : t('web.httpPortPlainHelp') }}</div>
            <div v-if="editingListener.httpPort && editingListener.httpPort === editingListener.port" class="form-help warn">{{ t('web.httpPortSame') }}</div>
            <!-- 跳转端口取访问地址中的端口（后端不识别转发入口），经协议分流/端口转发访问且未填访问端口时提醒填写 -->
            <div v-if="httpPortEntryWarn" class="form-help warn">{{ t('web.httpPortEntryWarn', { listen: editingListener.port, port: editingEntry!.port, rule: editingEntry!.rule }) }}</div>
          </el-form-item>
          <!-- 仅用于生成站点链接：经协议分流、端口映射或 CDN 访问时，对外的协议与端口可能与监听不同 -->
          <el-form-item :label="t('web.accessAddr')">
            <div class="access-row">
              <el-select v-model="editingListener.accessScheme" class="w-120" :empty-values="[null, undefined]">
                <el-option :label="t('web.accessSchemeAuto', { scheme: editingListener.tls ? 'https' : 'http' })" value="" />
                <el-option label="http" value="http" />
                <el-option label="https" value="https" />
              </el-select>
              <el-input-number v-model="accessPortInput" :min="1" :max="65535" :placeholder="String(editingEntry?.port || editingListener.port || '')" controls-position="right" class="w-160" />
            </div>
            <div class="form-help">{{ t('web.accessAddrHelp', { example: accessExample }) }}</div>
            <div v-if="editingEntry && !editingListener.accessPort" class="form-help">{{ entryText(editingEntry) }}</div>
          </el-form-item>
          <el-form-item v-if="editingListener.tls" :label="t('web.minTls')">
            <el-select v-model="editingListener.minTls" class="w-120">
              <el-option v-for="v in ['1.0', '1.1', '1.2', '1.3']" :key="v" :label="'TLS ' + v" :value="v" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="editingListener.tls" :label="t('web.plainHttp')">
            <el-radio-group v-model="editingListener.plainHttp">
              <el-radio-button value="">{{ t('web.plainHttpOff') }}</el-radio-button>
              <el-radio-button value="redirect">{{ t('web.plainHttpRedirect') }}</el-radio-button>
              <el-radio-button value="serve">{{ t('web.plainHttpServe') }}</el-radio-button>
            </el-radio-group>
            <span class="help">{{ t('web.plainHttpHelp') }}</span>
          </el-form-item>
          <el-form-item v-if="editingListener.tls" label="HTTP/3">
            <el-switch v-model="editingListener.http3" />
            <span class="help">{{ t('web.http3Help') }}</span>
          </el-form-item>
          <!-- ECH：加密 ClientHello 中的真实 SNI；密钥由服务端生成，这里只展示需要发布到 HTTPS 记录的公开配置 -->
          <el-form-item v-if="editingListener.tls && editingListener.ech" label="ECH">
            <el-switch v-model="editingListener.ech.enable" />
            <span class="help">{{ t('web.echHelp') }}</span>
          </el-form-item>
          <template v-if="editingListener.tls && editingListener.ech?.enable">
            <el-form-item :label="t('web.echPublicName')" :rules="[{ required: true, message: t('web.echPublicNameRequired'), trigger: 'blur' }]" prop="ech.publicName">
              <el-input v-model="editingListener.ech.publicName" placeholder="public.example.com" class="w-320" />
              <div class="form-help">{{ t('web.echPublicNameHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('web.echRecord')">
              <template v-if="echConfigShown">
                <el-input :model-value="editingListener.ech.configList" type="textarea" :rows="3" readonly class="ech-config" />
                <div class="ech-actions">
                  <el-button size="small" @click="copyText(editingListener.ech.configList ?? '')">{{ t('web.echCopyValue') }}</el-button>
                  <el-button size="small" @click="copyText(echRecordExample)">{{ t('web.echCopyRecord') }}</el-button>
                  <el-button size="small" @click="rotateEch">{{ t('web.echRotate') }}</el-button>
                </div>
                <div class="form-help">{{ t('web.echRecordHelp') }}</div>
              </template>
              <div v-else class="form-help">{{ t('web.echPending') }}</div>
              <div v-if="editingListener.http3" class="form-help warn">{{ t('web.echHttp3Note') }}</div>
            </el-form-item>
          </template>
          <el-form-item :label="t('web.acceptProxy')">
            <el-switch v-model="editingListener.acceptProxyProtocol" />
            <span class="help">{{ t('web.acceptProxyHelp') }}</span>
          </el-form-item>
          <el-form-item :label="t('common.autoFirewall')">
            <el-switch v-model="editingListener.autoFirewall" />
            <span class="help">{{ t('web.autoFirewallHelp') }}</span>
          </el-form-item>
          <el-form-item :label="t('common.remark')"><el-input v-model="editingListener.remark" /></el-form-item>
        </div>
        <!-- 复制监听时可选是否带上站点；分享链接的令牌可绕过认证，不随副本复制 -->
        <el-form-item v-if="copyListenerFrom && copySiteCount" :label="t('web.copySites')">
          <el-checkbox v-model="copyListenerSites">{{ t('web.copySitesLabel', { count: copySiteCount }) }}</el-checkbox>
          <div class="form-help">{{ t('web.copySitesHelp') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="listenerGuard.close()" @save="saveListener" />
      </template>
    </el-dialog>

    <el-dialog v-model="siteVisible" :title="siteIsDefault ? t('web.defaultSite') : readonly ? t('viewState.viewSite') : site.key ? t('web.editSite') : t('web.addSite')" width="760px" top="5vh" :fullscreen="isMobile" :before-close="siteGuard.beforeClose">
      <CopyHint :from="copySiteFrom" />
      <el-form ref="siteForm" :model="site" :rules="siteRules" label-width="130px" :label-position="labelPosition" :disabled="readonly">
        <el-alert v-if="siteIsDefault" :title="t('web.defaultSiteHint')" type="info" :closable="false" show-icon class="listener-hint" />
        <!-- 所属监听：新建或复制时决定建在哪个监听下（例如把 HTTP 站点复制到 HTTPS 监听），编辑已有站点时改动即在保存后移到该监听；
             默认站点属于所在监听，不能移动 -->
        <el-form-item v-if="!siteIsDefault && listeners.length > 1" :label="t('web.siteListener')">
          <el-select v-model="siteOwnerKey" class="w-full" @change="onSiteOwnerChange">
            <el-option v-for="o in listeners" :key="o.key" :label="listenerOption(o)" :value="o.key ?? ''" />
          </el-select>
          <div v-if="siteIndex >= 0 && siteOwnerKey !== siteFromKey" class="form-help">{{ t('web.siteListenerMoveHelp') }}</div>
          <div v-if="siteMovePlainRisk" class="form-help warn">{{ t('webBatch.movePlainWarnOne') }}</div>
        </el-form-item>
        <el-tabs v-model="siteTab">
          <el-tab-pane :label="t('web.tabBasic')" name="basic">
            <el-form-item v-if="!siteIsDefault" :label="t('web.domains')" prop="domains" required>
              <el-input v-model="domainsText" type="textarea" :rows="2" class="mono" :placeholder="t('web.domainsPlaceholder')" />
            </el-form-item>
            <el-form-item :label="t('common.name')"><el-input v-model="site.name" /></el-form-item>
            <GroupInput v-if="!siteIsDefault" v-model="site.group" :groups="allGroupNames" />
            <el-form-item :label="t('web.type')">
              <el-radio-group v-model="site.type">
                <el-radio-button value="proxy">{{ t('web.typeProxy') }}</el-radio-button>
                <el-radio-button value="redirect">{{ t('web.typeRedirect') }}</el-radio-button>
                <el-radio-button value="static">{{ t('web.typeStatic') }}</el-radio-button>
                <el-radio-button value="panel">{{ t('web.typePanel') }}</el-radio-button>
                <el-radio-button value="text">{{ t('web.typeText') }}</el-radio-button>
                <el-radio-button value="close">{{ t('web.typeClose') }}</el-radio-button>
              </el-radio-group>
              <div v-if="site.type === 'close'" class="form-help">{{ t('web.typeCloseHelp') }}</div>
              <div v-if="site.type === 'close'" class="form-help">{{ t('web.typeCloseLimit') }}</div>
              <!-- 断开连接类型没有安全页，“名单内放行、其余断开”需改用反向代理 + IP 访问控制 + 拒绝时断开连接（#53） -->
              <div v-if="site.type === 'close'" class="form-help">{{ t('web.typeCloseAllow') }}</div>
            </el-form-item>
            <el-form-item v-if="site.type === 'proxy'" :label="t('web.targets')" prop="targets" required>
              <el-input v-model="targetsText" type="textarea" :rows="2" class="mono" :placeholder="t('web.targetsPlaceholder')" />
            </el-form-item>
            <!-- 反向代理站点的后端连接选项紧跟后端地址；其他类型站点的放在安全页的按用户分流下面（#79） -->
            <ProxyOptions v-if="site.type === 'proxy'" v-model:site="site" :auth-on="localAuthOn" />
            <template v-if="site.type === 'proxy'">
              <el-form-item :label="t('web.locations')">
                <div class="locations">
                  <div v-for="(loc, i) in site.locations" :key="locKey(loc)" class="location">
                    <div class="location-row">
                      <el-input v-model="loc.prefix" class="mono location-prefix" placeholder="/api/" />
                      <ListInput
                        v-model="loc.targets"
                        :split="splitCsv"
                        separator=", "
                        class="mono location-targets"
                        :placeholder="t('web.locationTargetsPlaceholder')"
                      />
                      <el-button text type="danger" :icon="Trash2" @click="site.locations.splice(i, 1)" />
                    </div>
                    <!-- 去掉路径前缀：/api/users 发往后端为 /users，相当于 nginx 的 proxy_pass 带 URI（#86） -->
                    <el-checkbox v-model="loc.stripPrefix" class="location-strip">{{ t('web.locationStrip') }}</el-checkbox>
                    <!-- 该路径的 http:// 后端是否按明文 HTTP/2（h2c）连接：沿用站点或单独指定，用于 gRPC 与网页共用一个域名（NetBird） -->
                    <div class="location-h2c">
                      <span class="location-h2c-label">{{ t('web.locationH2c') }}</span>
                      <el-select :model-value="h2cMode(loc)" size="small" class="location-h2c-select" data-test="loc-h2c" @update:model-value="setH2cMode(loc, $event as string)">
                        <el-option value="inherit" :label="t('web.locationH2cInherit')" />
                        <el-option value="on" :label="t('web.locationH2cOn')" />
                        <el-option value="off" :label="t('web.locationH2cOff')" />
                      </el-select>
                    </div>
                    <!-- 该路径追加的请求头，与站点请求头共用预设和校验 -->
                    <HeaderEditor v-model="loc.requestHeaders" direction="request" :placeholder="t('web.locationHeadersPlaceholder')" :show-help="false" />
                  </div>
                  <el-button size="small" :icon="Plus" @click="site.locations.push({ prefix: '', targets: [], stripPrefix: false, requestHeaders: [] })">{{ t('web.addLocation') }}</el-button>
                  <div class="form-help">{{ t('web.locationsHelp') }}</div>
                  <div class="form-help">{{ t('web.locationStripHelp') }}</div>
                  <div class="form-help">{{ t('web.locationH2cHelp') }}</div>
                </div>
              </el-form-item>
            </template>
            <template v-if="site.type === 'redirect'">
              <el-form-item :label="t('web.redirectTo')" prop="redirectTo" required>
                <el-input v-model="site.redirectTo" placeholder="https://example.com" />
                <div class="form-help">{{ t('web.redirectHostHelp') }}</div>
                <div class="form-help">{{ t('web.redirectVarsHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('web.statusCode')">
                <el-select v-model="site.redirectCode" class="w-120">
                  <el-option v-for="c in [301, 302, 307, 308]" :key="c" :label="c" :value="c" />
                </el-select>
                <el-checkbox v-model="site.keepPath" class="inline">{{ t('web.keepPath') }}</el-checkbox>
              </el-form-item>
            </template>
            <template v-if="site.type === 'static'">
              <el-form-item :label="t('web.root')" prop="root" required><el-input v-model="site.root" placeholder="/data/www" /><ConfigDirHint :paths="[site.root]" /></el-form-item>
              <el-form-item :label="t('web.listDir')"><el-switch v-model="site.listDir" /></el-form-item>
              <el-form-item :label="t('web.cleanUrls')">
                <el-switch v-model="site.cleanUrls" />
                <div class="form-help">{{ t('web.cleanUrlsHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('web.spaFallback')">
                <el-switch v-model="site.spaFallback" />
                <div class="form-help">{{ t('web.spaFallbackHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('web.notFoundPage')"><el-input v-model="site.notFoundPage" class="w-260" placeholder="404.html" /></el-form-item>
            </template>
            <template v-if="site.type === 'panel'">
              <el-form-item :label="t('web.panel')" required>
                <el-select v-model="site.panel" class="w-260" :placeholder="t('web.panelPlaceholder')" data-test="site-panel">
                  <el-option v-for="p in panelOptions" :key="p.key" :label="p.enable ? p.name : `${p.name} (${t('common.disabled')})`" :value="p.key ?? ''" />
                </el-select>
                <a class="panel-manage" href="#/webpanels" target="_blank" rel="noopener">{{ t('web.panelManage') }}</a>
                <div v-if="!panelOptions.length" class="form-help warn">{{ t('web.panelNone') }}</div>
                <div class="form-help">{{ t('web.panelHelp') }}</div>
              </el-form-item>
            </template>
            <template v-if="site.type === 'text'">
              <el-form-item :label="t('web.statusCode')"><el-input-number v-model="site.statusCode" :min="100" :max="599" /></el-form-item>
              <el-form-item label="Content-Type"><ContentTypeInput v-model="site.contentType" /></el-form-item>
              <el-form-item :label="t('web.content')"><el-input v-model="site.text" type="textarea" :rows="4" />
                <div class="form-help">{{ t('web.textVarsHelp') }}</div>
              </el-form-item>
            </template>
            <el-form-item :label="t('web.accessLog')"><el-switch v-model="site.accessLog" /></el-form-item>
            <el-form-item :label="t('common.enable')"><el-switch v-model="site.enable" /></el-form-item>
          </el-tab-pane>
          <!-- 断开连接的站点不经过认证、访问控制、流量与请求头处理，只保留基本设置 -->
          <el-tab-pane v-if="site.type !== 'close'" :label="t('web.tabSecurity')" name="security">
            <el-form-item :label="t('web.auth')">
              <el-checkbox v-model="site.webAuth" :disabled="forwardAuthOn">{{ t('web.webAuth') }}</el-checkbox>
              <el-checkbox v-model="site.basicAuth" :disabled="forwardAuthOn">{{ t('web.basicAuth') }}</el-checkbox>
              <el-checkbox v-model="forwardAuthOn" :disabled="site.webAuth || site.basicAuth">{{ t('web.forwardAuth') }}</el-checkbox>
            </el-form-item>
            <template v-if="forwardAuthOn">
              <el-form-item :label="t('web.forwardAuthUrl')" required>
                <el-input v-model="site.forwardAuth.url" class="mono" placeholder="http://127.0.0.1:9091/api/authz/auth-request" />
                <div class="form-help">{{ t('web.forwardAuthUrlHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('web.forwardAuthLogin')">
                <el-input v-model="site.forwardAuth.loginUrl" class="mono" placeholder="https://auth.example.com/?rd={url}&rm={method}" />
                <div class="form-help">{{ t('web.forwardAuthLoginHelp') }}</div>
              </el-form-item>
              <!-- 认证服务在 401 中给出动态登录地址（如 Casdoor）时使用；填写了静态登录地址时以静态地址为准，开关置灰 -->
              <el-form-item :label="t('web.forwardAuthLoginFromLocation')">
                <el-switch v-model="site.forwardAuth.loginFromLocation" :disabled="!!site.forwardAuth.loginUrl?.trim()" />
                <div class="form-help">{{ t('web.forwardAuthLoginFromLocationHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('web.forwardAuthHeaders')">
                <el-input v-model="fwdHeadersText" class="mono" placeholder="Remote-User, Remote-Groups, Remote-Email, Remote-Name" />
              </el-form-item>
            </template>
            <el-form-item v-if="site.webAuth || site.basicAuth" :label="t('web.sharedUsersSite')">
              <el-checkbox v-model="site.sharedUsers">{{ t('web.sharedUsersSiteLabel') }}</el-checkbox>
              <div class="form-help">{{ t('web.sharedUsersSiteHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="site.webAuth || site.basicAuth" :label="t('web.users')">
              <el-input v-model="usersText" type="textarea" :rows="3" class="mono" :placeholder="t('web.usersPlaceholder')" />
              <div class="form-help">{{ t('web.usersHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="site.webAuth" :label="t('web.thirdParty')">
              <el-input v-model="oauthUsersText" type="textarea" :rows="2" class="mono" :placeholder="t('web.oauthUsersPlaceholder')" />
              <div class="form-help">{{ t('web.providerHelp') }}</div>
            </el-form-item>
            <!-- 登录页样式：空为跟随全局外观（认证用户页设置），品牌项与自定义 CSS 始终使用全局设置 -->
            <el-form-item v-if="site.webAuth" :label="t('loginPage.siteStyle')" data-test="login-style">
              <el-select v-model="site.loginStyle" class="w-260" :empty-values="[null, undefined]">
                <el-option :label="t('loginPage.followGlobal')" value="" />
                <el-option v-for="id in [LOGIN_STYLE_DEFAULT, ...builtinLoginStyles]" :key="id" :label="t(`loginPage.styles.${id}`)" :value="id" />
              </el-select>
              <el-button link type="primary" class="login-look-link" @click="loginPageVisible = true">{{ t('loginPage.editGlobal') }}</el-button>
              <div class="form-help">{{ t('loginPage.siteStyleHelp') }}</div>
            </el-form-item>
            <!-- 按用户分流与传递身份信息依赖认证结果，启用认证后显示；非反向代理站点未命中规则的用户按站点类型处理（#79） -->
            <template v-if="localAuthOn">
              <el-form-item :label="t('web.userRoutes')" data-test="user-routes">
                <div class="locations">
                  <div v-for="(ur, i) in site.userRoutes" :key="locKey(ur)" class="location">
                    <div class="location-row">
                      <ListInput v-model="ur.users" :split="splitCsv" separator=", " class="mono user-route-users" :placeholder="t('web.userRouteUsersPlaceholder')" />
                      <ListInput v-model="ur.targets" :split="splitCsv" separator=", " class="mono location-targets" :placeholder="t('web.userRouteTargetsPlaceholder')" />
                      <el-button text type="danger" :icon="Trash2" :aria-label="t('common.delete')" @click="site.userRoutes.splice(i, 1)" />
                    </div>
                  </div>
                  <el-button size="small" :icon="Plus" @click="site.userRoutes.push({ users: [], targets: [] })">{{ t('web.addUserRoute') }}</el-button>
                  <div class="form-help">{{ t('web.userRoutesHelp') }}</div>
                  <div v-if="site.type !== 'proxy'" class="form-help" data-test="user-routes-default">{{ t('web.userRoutesDefaultHelp', { type: typeText(site.type) }) }}</div>
                </div>
              </el-form-item>
              <ProxyOptions v-if="site.type !== 'proxy' && hasBackends" v-model:site="site" :auth-on="localAuthOn" />
              <!-- 身份请求头：每行把一项身份信息写入一个请求头；邮箱、显示名、分组只有共享用户或转发认证才有 -->
              <!-- 身份信息只写给反向代理的后端：非反向代理站点要有按用户分流规则才显示 -->
              <el-form-item v-if="hasBackends" :label="t('web.identityHeaders')" data-test="identity-headers">
                <div class="locations">
                  <div v-for="(ih, i) in site.identityHeaders" :key="locKey(ih)" class="location-row">
                    <el-select v-model="ih.field" class="identity-field" :aria-label="t('web.identityField')">
                      <el-option
                        v-for="f in identityFields"
                        :key="f"
                        :value="f"
                        :label="t(identityFieldLabels[f])"
                        :disabled="f !== 'user' && !richIdentityOn"
                      />
                    </el-select>
                    <el-input v-model="ih.header" class="mono location-targets" :placeholder="identityPlaceholders[ih.field]" :aria-label="t('web.identityHeaderName')" />
                    <el-button text type="danger" :icon="Trash2" :aria-label="t('common.delete')" @click="site.identityHeaders.splice(i, 1)" />
                  </div>
                  <div class="identity-actions">
                    <el-button size="small" :icon="Plus" @click="addIdentityHeader">{{ t('web.addIdentityHeader') }}</el-button>
                    <el-button v-if="missingIdentityPresets.length" size="small" @click="addIdentityPresets">{{ t('web.addIdentityPresets') }}</el-button>
                  </div>
                  <div class="form-help">{{ t('web.identityHeadersHelp') }}</div>
                  <div v-if="!richIdentityOn" class="form-help">{{ t('web.identityFieldsHint') }}</div>
                </div>
              </el-form-item>
            </template>
            <el-form-item :label="t('web.ipAccess')">
              <el-radio-group v-model="site.ipMode">
                <el-radio-button value="">{{ t('web.off') }}</el-radio-button>
                <el-radio-button value="whitelist">{{ t('web.whitelist') }}</el-radio-button>
                <el-radio-button value="blacklist">{{ t('web.blacklist') }}</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="site.ipMode" :label="t('web.ipRange')">
              <el-input v-model="ipText" type="textarea" :rows="3" class="mono" :placeholder="t('web.ipRangePlaceholder')" />
            </el-form-item>
            <el-form-item v-if="site.ipMode" :label="t('web.ipSets')">
              <el-select v-model="site.ipSets" multiple filterable :placeholder="t('web.ipSetsPlaceholder')" :no-data-text="t('web.ipSetsEmpty')" class="w-full">
                <el-option v-for="o in ipLists" :key="o.key" :label="o.name" :value="o.key">
                  <span>{{ o.name }}</span>
                  <span v-if="!o.loaded" class="opt-warn">{{ t('web.ipSetNotLoaded') }}</span>
                </el-option>
              </el-select>
              <div class="form-help">{{ site.ipMode === 'whitelist' ? t('web.ipSetsWhitelistHelp') : t('web.ipSetsHelp') }}</div>
            </el-form-item>
            <!-- 优先拒绝名单（#95）：先于白名单、黑名单判断，与访问控制模式无关，实现“先黑后白” -->
            <el-form-item :label="t('web.ipDeny')" data-test="ip-deny">
              <el-input v-model="ipDenyText" type="textarea" :rows="2" class="mono" :placeholder="t('web.ipRangePlaceholder')" />
              <div class="form-help">{{ t('web.ipDenyHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('web.ipDenySets')" data-test="ip-deny-sets">
              <el-select v-model="site.ipDenySets" multiple filterable :placeholder="t('web.ipSetsPlaceholder')" :no-data-text="t('web.ipSetsEmpty')" class="w-full">
                <el-option v-for="o in ipLists" :key="o.key" :label="o.name" :value="o.key">
                  <span>{{ o.name }}</span>
                  <span v-if="!o.loaded" class="opt-warn">{{ t('web.ipSetNotLoaded') }}</span>
                </el-option>
              </el-select>
            </el-form-item>
            <!-- 敲门准入与登录后放行：敲门模块未启用且站点没有设置时不显示 -->
            <SiteKnock v-if="knockAvailable || site.knock || site.knockGrant.rule" v-model:site="site" :listener="siteAccessListener" :is-default="siteIsDefault" />
            <SiteAccess v-model:site="site" :tls="siteTls" :port="sitePort" :ip-lists="ipLists" />
            <el-form-item :label="t('web.denyAction')">
              <el-radio-group v-model="site.denyClose">
                <el-radio-button :value="false">{{ t('web.deny403') }}</el-radio-button>
                <el-radio-button :value="true">{{ t('web.denyClose') }}</el-radio-button>
              </el-radio-group>
              <div class="form-help">{{ t('web.denyActionHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="wafAvailable" :label="t('web.wafInstance')">
              <el-select v-model="site.waf" clearable value-on-clear="" :placeholder="t('web.wafNone')" class="w-260">
                <el-option v-for="w in wafInstances" :key="w.key" :label="w.name" :value="w.key" />
                <el-option v-if="site.waf && !wafInstances.some((w) => w.key === site.waf)" :label="site.waf + t('web.wafMissingSuffix')" :value="site.waf" />
              </el-select>
            </el-form-item>
            <!-- 后台登录免认证：已登录 Gately 后台的管理员访问本站点不再认证，需要单点登录域（在认证用户页设置） -->
            <el-form-item v-if="site.webAuth || site.basicAuth" :label="t('web.adminPass')" data-test="admin-pass">
              <el-checkbox v-model="site.adminPass">{{ t('web.adminPassLabel') }}</el-checkbox>
              <div class="form-help">{{ t('web.adminPassHelp') }}</div>
              <el-alert v-if="site.adminPass && !ssoDomainSet" type="warning" :closable="false" show-icon style="margin-top: 8px" data-test="admin-pass-sso-warn" :title="t('web.adminPassNoSSO')" />
            </el-form-item>
            <!-- 信任已认证用户（#81）：只认 Gately 自己的基本认证与网页认证，转发认证由外部服务判断身份，不显示 -->
            <el-form-item v-if="site.webAuth || site.basicAuth" :label="t('web.trustAuthUsers')" data-test="trust-auth-users">
              <el-checkbox v-model="site.trustAuthUsers">{{ t('web.trustAuthUsersLabel') }}</el-checkbox>
              <div class="form-help">{{ t('web.trustAuthUsersHelp') }}</div>
            </el-form-item>
            <!-- 双层 Gately（#81）：本站点只做反向代理与 WAF、由后端 Gately 负责登录时，按后端签发的认证标记放行已登录用户 -->
            <el-form-item v-if="site.type === 'proxy' && !localAuthOn" :label="t('web.trustBackendAuth')" data-test="trust-backend-auth">
              <el-checkbox v-model="site.trustBackendAuth">{{ t('web.trustBackendAuthLabel') }}</el-checkbox>
              <div class="form-help">{{ t('web.trustBackendAuthHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('web.cors')"><el-switch v-model="site.cors" /></el-form-item>
          </el-tab-pane>
          <el-tab-pane v-if="site.type !== 'close'" :label="t('web.tabTraffic')" name="traffic">
            <SiteTraffic v-model:site="site" :cache-target="siteCacheTarget" :has-backends="hasBackends" />
          </el-tab-pane>
          <!-- 错误页：断开连接与固定文本站点不产生错误页；默认站点的设置同时用于未匹配任何站点的 404，始终显示 -->
          <el-tab-pane v-if="siteIsDefault || site.type !== 'close'" :label="t('errorPages.tab')" name="errorPage" lazy>
            <ErrorPagePicker v-model="site.errorPage" :site-type="site.type" :is-default="siteIsDefault" :not-found-page="site.notFoundPage" />
          </el-tab-pane>
          <el-tab-pane v-if="site.type !== 'close'" :label="t('web.tabHeaders')" name="headers">
            <el-form-item :label="t('web.requestHeaders')">
              <HeaderEditor v-model="site.requestHeaders" direction="request" :placeholder="t('web.requestHeadersPlaceholder')" />
              <div class="form-help">{{ t('web.headerVarsHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('web.responseHeaders')">
              <HeaderEditor v-model="site.responseHeaders" direction="response" :placeholder="t('web.responseHeadersPlaceholder')" />
            </el-form-item>
            <!-- robots.txt 与 favicon.ico 由 Gately 直接响应（#137） -->
            <el-divider content-position="left">{{ t('siteFiles.divider') }}</el-divider>
            <SiteFiles v-model:site="site" />
          </el-tab-pane>
        </el-tabs>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="siteGuard.close()" @save="saveSite" />
      </template>
    </el-dialog>

    <el-dialog v-model="settingsVisible" :title="t('web.settingsTitle')" width="640px" :fullscreen="isMobile" :before-close="settingsGuard.beforeClose">
      <el-form v-if="settings" :model="settings" label-width="150px" :label-position="labelPosition">
        <el-form-item :label="t('web.enableModule')"><el-switch v-model="settings.enable" /></el-form-item>
        <el-form-item :label="t('web.trustedProxies')">
          <el-input v-model="trustedText" type="textarea" :rows="4" class="mono" :placeholder="t('web.trustedPlaceholder')" />
        </el-form-item>
        <!-- 全局内网网段：导航面板内外网判断与站点准入“局域网地址无需放行”共用 -->
        <el-form-item :label="t('web.lanCidrs')" data-test="web-lan-cidrs">
          <el-input v-model="lanCidrsText" type="textarea" :rows="2" class="mono" placeholder="100.64.0.0/10" />
          <div class="form-help">{{ t('web.lanCidrsHelp') }}</div>
        </el-form-item>
        <!-- 站点在 CDN / WAF 之后时，按可信代理的请求头取得访客真实地址 -->
        <el-divider content-position="left">{{ t('web.realIPDivider') }}</el-divider>
        <el-form-item :label="t('web.realIPFrom')">
          <el-input v-model="realIPFromText" type="textarea" :rows="3" class="mono" :placeholder="t('web.realIPFromPlaceholder')" />
          <div class="form-help">{{ t('web.realIPFromHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('web.realIPHeaders')">
          <el-select
            v-model="realIPHeaders"
            multiple
            filterable
            allow-create
            default-first-option
            :reserve-keyword="false"
            :disabled="!settings.realIPFrom?.length"
            :placeholder="t('web.realIPHeadersPlaceholder')"
            style="width: 100%"
          >
            <el-option v-for="h in realIPHeaderOptions" :key="h" :label="h" :value="h" />
          </el-select>
          <div class="form-help">{{ t('web.realIPHeadersHelp') }}</div>
        </el-form-item>
        <!-- 可信代理写入访客源端口的请求头（#83）；从请求头取得访客地址时源端口只能来自这里 -->
        <el-form-item :label="t('web.realPortHeader')">
          <el-select
            v-model="realPortHeader"
            filterable
            allow-create
            clearable
            default-first-option
            :reserve-keyword="false"
            :disabled="!settings.realIPFrom?.length"
            :placeholder="t('web.realPortHeaderPlaceholder')"
            style="width: 100%"
          >
            <el-option v-for="h in realPortHeaderOptions" :key="h" :label="h" :value="h" />
          </el-select>
          <div class="form-help">{{ t('web.realPortHeaderHelp') }}</div>
        </el-form-item>
        <!-- 双层 Gately（#81）：外层只做 WAF、内层负责登录时，两端填写相同的密钥，内层签发认证标记、外层校验放行 -->
        <el-divider content-position="left">{{ t('web.authMarkerDivider') }}</el-divider>
        <el-form-item :label="t('web.authMarkerKey')" data-test="auth-marker-key">
          <div class="marker-key">
            <SecretInput v-model="settings.authMarkerKey" class="mono" :placeholder="t('web.authMarkerKeyPlaceholder')" :reveal="secretOf('/api/webservice/settings/secrets/marker', 'authMarkerKey')" />
            <el-button @click="generateMarkerKey">{{ t('web.authMarkerGenerate') }}</el-button>
            <el-button :disabled="!settings.authMarkerKey" @click="copyMarkerKey">{{ t('common.copy') }}</el-button>
          </div>
          <div class="form-help">{{ t('web.authMarkerKeyHelp') }}</div>
        </el-form-item>
        <el-divider content-position="left">{{ t('web.thirdPartyDivider') }}</el-divider>
        <el-form-item :label="t('web.callbackBase')">
          <el-input v-if="settings" v-model="settings.oauthCallbackBase" :placeholder="t('web.callbackPlaceholder')" />
          <div class="form-help">{{ t('web.callbackHelp', { url: (settings?.oauthCallbackBase || 'https://...').replace(/\/$/, '') + '/__gately_auth/oauth/callback' }) }}</div>
        </el-form-item>
        <OAuthProviders v-if="settings" v-model="settings.oauthProviders" secrets-url="/api/webservice/settings/secrets/oauth" />
        <el-divider content-position="left">{{ t('web.sharedUsersDivider') }}</el-divider>
        <!-- 共享用户与 OIDC 身份提供方在「认证用户」页面集中管理，这里只显示摘要 -->
        <el-form-item :label="t('web.sharedUsers')">
          <div class="users-summary">
            <span>{{ t('web.usersSummary', { users: settings.authUsers.length, clients: settings.oidc.clients.length }) }}</span>
            <el-tag size="small" :type="settings.oidc.enable ? 'success' : 'info'">{{ settings.oidc.enable ? t('web.oidcOn') : t('web.oidcOff') }}</el-tag>
            <router-link to="/web/users" class="users-link" @click="settingsVisible = false">{{ t('web.manageUsers') }}</router-link>
          </div>
          <div class="form-help">{{ t('web.manageUsersHelp') }}</div>
        </el-form-item>
        <AccessSettings v-if="settings" v-model:auto-ban-seconds="settings.autoBanSeconds" />
        <IPListsManager v-if="settings" @changed="loadIPLists" />
        <!-- 自定义错误页面库：各站点在「错误页」页签中引用 -->
        <el-divider content-position="left">{{ t('errorPages.managerTitle') }}</el-divider>
        <el-form-item :label="t('errorPages.library')">
          <el-button size="small" :icon="FileCode" data-test="settings-error-pages" @click="errorPagesVisible = true">{{ t('errorPages.manage') }}</el-button>
          <div class="form-help">{{ t('errorPages.managerHelp') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter @cancel="settingsGuard.close()" @save="saveSettings" />
      </template>
    </el-dialog>
    <NginxImport ref="nginxImport" @imported="load" />
    <QuickSite ref="quickSite" @done="load" @diagnose="(lk, sk) => withRow(lk, sk, openDiagnose)" />
    <RouteMatch ref="routeMatch" :listeners="listeners" />
    <ErrorPagesManager v-model="errorPagesVisible" />
    <LoginPageEditor v-if="loginPageVisible" v-model="loginPageVisible" @closed="loginPageVisible = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  ChevronDown,
  ChevronsDownUp,
  ChevronsUpDown,
  ChevronUp,
  CopyPlus,
  Eye,
  FileCode,
  FileInput,
  Globe,
  GripVertical,
  ListChecks,
  Pencil,
  Plus,
  WandSparkles,
  Search,
  Server,
  Shield,
  ShieldAlert,
  ShieldBan,
  ShieldCheck,
  SlidersHorizontal,
  Trash2,
  ArrowRightLeft,
  Route as RouteIcon,
} from 'lucide-vue-next'
import { api, errorText, getIfChanged, type OAuthProvider } from '../api'
import { confirmImpact } from '../composables/useImpactConfirm'
import ListPager from '../components/ListPager.vue'
import { useGroupPagers } from '../composables/useGroupPagers'
import { isReadonly as readonly, moduleEnabled as navModuleEnabled } from '../nav'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { deleteListenerText as deleteListenerMessage } from '../impactConfirm'
import GroupHeader from '../components/GroupHeader.vue'
import ConfigDirHint from '../components/ConfigDirHint.vue'
import ListModes from '../components/ListModes.vue'
import SortToolbar from '../components/SortToolbar.vue'
import WebSiteActions from '../components/WebSiteActions.vue'
import WebSiteStats from '../components/WebSiteStats.vue'
import WebToolbarMore from '../components/WebToolbarMore.vue'
import { offPageCount } from '../webToolbar'
import WebBatch from '../components/WebBatch.vue'
import { crossListenerDrop, type MoveListener, type SiteRef } from '../siteMove'
import GroupInput from '../components/GroupInput.vue'
import { useGroupRename, useSortSelect } from '../composables/useGroupSort'
import { buildSections, displayItems as displayGroupItems, dropTarget, flatten, moveInto, moveSection, moveStep, renameSection, selectableIds, type GroupItem, type Section } from '../groupSort'
import PageHeader from '../components/PageHeader.vue'
import LoadError from '../components/LoadError.vue'
import ModuleBanner from '../components/ModuleBanner.vue'
import CompactToggle from '../components/CompactToggle.vue'
import EntityCard from '../components/EntityCard.vue'
import { useCompactView } from '../composables/useCompactView'
import { useCollapsed } from '../composables/useCollapsed'
import OAuthProviders from '../components/OAuthProviders.vue'
import SecretInput from '../components/SecretInput.vue'
import { SECRET_MASK, fetchSecret, secretOf } from '../secrets'
import { copyText } from '../composables/useClipboard'
import { oidcFromAPI, type OIDCSettings } from '../oidc'
import { type AuthUser, fromAPI } from '../sharedUsers'
import AccessSettings from '../components/AccessSettings.vue'
import IPListsManager from '../components/IPListsManager.vue'
import NginxImport from '../components/NginxImport.vue'
import QuickSite from '../components/QuickSite.vue'
import RouteMatch from '../components/RouteMatch.vue'
import SiteTraffic, { type BackendTimeouts, type CacheSettings, type CacheTarget, type ClientTimeouts, type Rewrite } from '../components/SiteTraffic.vue'
import SiteStats from '../components/SiteStats.vue'
import SiteDiagnose from '../components/SiteDiagnose.vue'
import SiteConns from '../components/SiteConns.vue'
import SiteLogDialog from '../components/SiteLogDialog.vue'
import SiteAccess, { type PathRule, type ShareLink } from '../components/SiteAccess.vue'
import SiteKnock from '../components/SiteKnock.vue'
import { emptyKnockGrant, type KnockGrant } from '../siteKnock'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import UrlLink from '../components/UrlLink.vue'
import { echHttpsRecord } from '../ech'
import { accessPort, accessScheme, forwardedEntry, siteLink, type ForwardEntry, type ForwardSource, type SiteLink } from '../siteUrl'
import { listenErrorKind } from '../netaddr'
import { certRequestDomains, siteCertState, type SiteCert, type SiteCertState } from '../siteCert'
import { loadForwardSources } from '../forwardSources'
import { useFormLayout } from '../composables/useIsMobile'
import { validateForm } from '../composables/useFormValidate'
import { useListText, splitLines } from '../composables/useListText'
import { h2cMode, setH2cMode } from '../locationH2c'
import ListInput from '../components/ListInput.vue'
import HeaderEditor from '../components/HeaderEditor.vue'
import ContentTypeInput from '../components/ContentTypeInput.vue'
import ProxyOptions from '../components/ProxyOptions.vue'
import ErrorPagePicker from '../components/ErrorPagePicker.vue'
import SiteFiles from '../components/SiteFiles.vue'
import ErrorPagesManager from '../components/ErrorPagesManager.vue'
import { emptyErrorPage, normalizeErrorPage, type ErrorPageOptions } from '../errorPages'
import { builtinLoginStyles, LOGIN_STYLE_DEFAULT } from '../loginPage'
import LoginPageEditor from '../components/LoginPageEditor.vue'
import { usePolling } from '../composables/usePolling'

interface Site {
  key?: string
  name: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  domains: string[]
  type: string
  targets: string[] | null
  insecureSkipVerify: boolean
  useTargetHost: boolean
  disableKeepAlives: boolean
  sendProxyProtocol: boolean
  forwardedHeaders: boolean
  // 连接 HTTPS 后端时使用访客域名作为 SNI（后端按 SNI 分流时需要）
  upstreamSniFromHost: boolean
  upstreamH2c: boolean
  // 连接后端使用的出站代理，留空直连
  upstreamProxy?: string
  // 后端是负责认证的另一台 Gately 时，把 Gately 登录 Cookie 原样转发给它
  passAuthCookies: boolean
  forwardAdminCookies: boolean
  locations: Location[]
  userRoutes: UserRoute[]
  // 把认证用户的身份信息写入请求头传给后端
  identityHeaders: IdentityHeader[]
  // 旧版“传递用户名”，编辑时并入 identityHeaders，保存时不再提交
  userHeader?: string
  redirectTo: string
  redirectCode: number
  keepPath: boolean
  root: string
  listDir: boolean
  cleanUrls: boolean
  notFoundPage: string
  spaFallback: boolean
  // 导航面板站点引用的面板 key
  panel: string
  text: string
  contentType: string
  statusCode: number
  basicAuth: boolean
  webAuth: boolean
  // 同时接受全局设置中的共享用户（支持 TOTP 与单点登录）
  sharedUsers: boolean
  users: string[] | null
  oauthUsers: string[] | null
  ipMode: string
  ipList: string[] | null
  // ipSets 为引用的订阅 IP 列表 key
  ipSets: string[] | null
  // 优先拒绝名单：手填 IP / 网段与引用的订阅 IP 列表 key，先于白名单、黑名单判断
  ipDenyList: string[] | null
  ipDenySets: string[] | null
  requestHeaders: string[] | null
  responseHeaders: string[] | null
  cors: boolean
  accessLog: boolean
  waf: string
  remark: string
  authOptional: boolean
  // adminPass 为 true 时已登录 Gately 后台的管理员免认证（需单点登录域），需启用基本认证或网页认证
  adminPass?: boolean
  // trustAuthUsers 为 true 时通过本站点 Gately 认证的访客跳过 WAF 与路径探测计数（#81），需启用基本认证或网页认证
  trustAuthUsers?: boolean
  // trustBackendAuth 为 true 时按后端 Gately 签发的认证标记放行已登录用户（双层 Gately，#81），仅不自己认证的反向代理站点
  trustBackendAuth?: boolean
  forwardAuth: { url: string; loginUrl: string; loginFromLocation?: boolean; copyHeaders: string[] | null }
  countryMode: string
  countries: string[] | null
  // denyClose 为 true 时访问控制拒绝的请求直接断开连接（记为 444），不返回 403
  denyClose: boolean
  // knock 为准入的敲门规则 key：来源地址须持有该规则的有效授权才能访问；knockLan 为局域网地址免放行
  knock?: string
  knockLan?: boolean
  // knockLanCidrs 为开启 knockLan 时额外视为局域网的 IP 或 CIDR
  knockLanCidrs?: string[]
  // knockGrant 为放行入口：访客通过本站点认证后为其地址登记敲门授权
  knockGrant: KnockGrant
  rules: PathRule[]
  shareLinks: ShareLink[]
  lbPolicy: string
  health: { enable: boolean; mode: string; path: string; interval: number; timeout: number; fails: number; passes: number }
  // 连接后端的超时（秒），0 为默认值
  timeouts: BackendTimeouts
  // 对访客的读写空闲超时（秒），0 为默认值
  clientTimeouts: ClientTimeouts
  compress: boolean
  rateLimit: { enable: boolean; rate: number; burst: number; maxConns: number }
  cache: CacheSettings
  rewrites: Rewrite[]
  // errorPage 为 404 与 5xx 错误页的样式与拦截后端错误的设置
  errorPage: ErrorPageOptions
  // robots 为站点自带的 robots.txt 模式（空为不处理，disallow 禁止爬虫，custom 使用 robotsText），favicon 为上传的站点图标（data: 地址）
  robots: string
  robotsText: string
  favicon: string
  // loginStyle 为网页认证页面的样式：空为跟随全局外观，default 为默认样式，其余为内置样式
  loginStyle: string
}

// Location 把某个路径前缀分到另一组后端
interface Location {
  prefix: string
  targets: string[] | null
  stripPrefix: boolean
  requestHeaders: string[] | null
  // 该路径的 h2c 设置：未设置沿用站点，true/false 覆盖站点
  upstreamH2c?: boolean | null
}

// IdentityField 为身份请求头可传递的字段
type IdentityField = 'user' | 'email' | 'name' | 'groups'

// IdentityHeader 把认证用户的一项身份信息写入请求头
interface IdentityHeader {
  header: string
  field: IdentityField
}

// UserRoute 把列出的认证用户分到另一组后端
interface UserRoute {
  users: string[] | null
  targets: string[] | null
}

interface Listener {
  key?: string
  name: string
  enable: boolean
  network: string
  listenIp: string
  port: number
  tls: boolean
  minTls: string
  http3: boolean
  // ECH 设置：keys 与 configList 只读，由服务端生成，保存时被忽略
  ech?: { enable: boolean; publicName: string; configList?: string; keys?: { id: number; publicName: string; created: string }[] }
  // 开启 HTTPS 后同端口收到明文 HTTP 的处理方式：'' 不接受，redirect 跳转到 HTTPS，serve 直接服务
  plainHttp?: '' | 'redirect' | 'serve'
  // 额外的明文 HTTP 端口（0 为不开启）与其处理方式：redirect 跳转到主端口的 HTTPS，serve 直接服务；主端口为 HTTP 时只能 serve
  httpPort?: number
  httpPortMode?: '' | 'redirect' | 'serve'
  acceptProxyProtocol: boolean
  // 浏览器访问站点用的协议与端口，只用于生成站点链接；'' 按 tls 推算，0 使用监听端口
  accessScheme?: '' | 'http' | 'https'
  accessPort?: number
  // 在本机防火墙自动放行监听端口（仅 Linux）
  autoFirewall?: boolean
  sites: Site[] | null
  default: Site
  remark: string
}

interface ListenerView extends Listener {
  key: string
  running: boolean
  error?: string
  stats: Record<string, { requests: number; active: number; errors: number }>
  upstreams?: Record<string, { url: string; healthy: boolean }[]>
  // 自动放行防火墙的结果说明与是否失败
  firewall?: string
  firewallFailed?: boolean
  // HTTPS 监听中各站点域名匹配到的证书，键为站点 key
  siteCerts?: Record<string, SiteCert[]>
}

interface SiteRow {
  site: Site
  index: number
  isDefault: boolean
}

const { t, locale } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
const router = useRouter()
const route = useRoute()

// dialogOnly 为 true 时本组件只作为编辑弹窗使用（网络拓扑页原地编辑），不渲染列表、不轮询；
// 保存成功后触发 saved，由宿主刷新自己的数据
const props = defineProps<{ dialogOnly?: boolean }>()
const emit = defineEmits<{ saved: [] }>()
const compact = useCompactView('web')
const listeners = ref<ListenerView[]>([])
// 每个监听下的站点列表可单独收起，状态按监听 key 持久化
const { isCollapsed, setCollapsed, setAll, allCollapsed } = useCollapsed('web')
const allListenersCollapsed = allCollapsed(() => listeners.value.map((l) => l.key))
const wafInstances = ref<{ key: string; name: string }[]>([])
const nginxImport = ref<InstanceType<typeof NginxImport>>()
const quickSite = ref<InstanceType<typeof QuickSite>>()
const routeMatch = ref<InstanceType<typeof RouteMatch>>()
// ipLists 为订阅的 IP 列表，供站点与路径规则的访问控制引用
const ipLists = ref<{ key: string; name: string; loaded: boolean }[]>([])
const loading = ref(true)
const saving = ref(false)
const listenerVisible = ref(false)
const editingListener = ref<Listener>(emptyListener())
const siteVisible = ref(false)
// panelOptions 为导航面板库，供导航面板类型的站点选择，也用于列表中显示面板名称
const panelOptions = ref<{ key?: string; name: string; enable: boolean }[]>([])

async function loadPanels() {
  try {
    panelOptions.value = (await api.get<{ key?: string; name: string; enable: boolean }[]>('/api/webservice/panels')).map(({ key, name, enable }) => ({ key, name, enable }))
  } catch {
    // 读取失败时只是无法选择面板，保存时后端会报错
  }
}

// errorPagesVisible 为自定义错误页面库对话框（从设置中打开）
const errorPagesVisible = ref(false)
// loginPageVisible 为网页认证页面外观对话框（从站点的登录页样式旁打开）
const loginPageVisible = ref(false)
const siteTab = ref('basic')
// 监听与站点表单的引用与前端校验规则：必填项未填时标红并聚焦，不必等后端返回 toast
const listenerForm = ref<FormInstance>()
const siteForm = ref<FormInstance>()
const listenerRules = computed<FormRules>(() => ({
  port: [{ required: true, type: 'number', min: 1, max: 65535, message: t('web.portRequired'), trigger: 'change' }],
}))
// listRule 校验列表字段至少有一项（域名、后端地址为数组）
function listRule(message: string) {
  return {
    trigger: 'blur',
    validator: (_r: unknown, v: string[] | undefined, cb: (e?: Error) => void) => cb((v ?? []).some((x) => x.trim()) ? undefined : new Error(message)),
  }
}
// textRule 校验文本字段非空
function textRule(message: string) {
  return { trigger: 'blur', validator: (_r: unknown, v: string | undefined, cb: (e?: Error) => void) => cb((v ?? '').trim() ? undefined : new Error(message)) }
}
const siteRules = computed<FormRules>(() => ({
  domains: [listRule(t('web.domainsRequired'))],
  targets: [listRule(t('web.targetsRequired'))],
  redirectTo: [textRule(t('web.redirectToRequired'))],
  root: [textRule(t('web.rootRequired'))],
}))
const site = ref<Site>(emptySite())
const siteIsDefault = ref(false)
let siteOwner: ListenerView | null = null
// 分享链接地址需要所属监听器的协议与端口，随所选的所属监听变化
const siteTls = ref(false)
const sitePort = ref(0)
// siteAccessListener 为站点所属监听的访问协议与端口，用于拼出放行入口地址
const siteAccessListener = computed(() => {
  const l = listeners.value.find((x) => x.key === siteOwnerKey.value)
  return { tls: siteTls.value, port: sitePort.value, accessScheme: l?.accessScheme, accessPort: l?.accessPort }
})
// knockAvailable 表示敲门模块已启用，站点可以选择敲门准入与放行入口
const knockAvailable = computed(() => navModuleEnabled('knock'))
// siteIndex 为编辑中的站点在所属监听中的下标，新建与复制为 -1
const siteIndex = ref(-1)
// 复制监听、站点时的模板，普通新增与编辑时为 null
const copyListenerFrom = ref<CopySource | null>(null)
const copySiteFrom = ref<CopySource | null>(null)
// 复制监听时是否带上站点，以及模板中的站点数
const copyListenerSites = ref(true)
const copySiteCount = ref(0)
// siteOwnerKey 为编辑框中选择的所属监听：新建与复制时就是站点要建在的监听（复制到同一监听时副本排在模板之后，否则追加到末尾）；
// 编辑已有站点时 siteFromKey 为站点当前所在的监听，二者不同即在保存后移到所选监听
const siteOwnerKey = ref('')
const siteFromKey = ref('')
let copySiteSource: { listener: string; index: number } | null = null
// siteCacheTarget 指向编辑中的已保存站点，用于查看与清空其运行中的响应缓存；新建与复制时为 null
const siteCacheTarget = computed<CacheTarget | null>(() => {
  if (!siteVisible.value || !siteFromKey.value) {
    return null
  }
  if (siteIsDefault.value) {
    return { listener: siteFromKey.value, site: 'default' }
  }
  if (siteIndex.value >= 0 && site.value.key) {
    return { listener: siteFromKey.value, site: site.value.key }
  }
  return null
})
const settingsVisible = ref(false)
const { isMobile, labelPosition } = useFormLayout()
// moduleEnabled 为模块全局开关，undefined 表示尚未加载
const moduleEnabled = ref<boolean>()
const moduleOff = computed(() => moduleEnabled.value === false)
// WAF 模块是否可用：定制构建可能没有编译 WAF，此时不读取实例，站点中也不显示 WAF 选项
const wafAvailable = computed(() => navModuleEnabled('waf'))
const enabling = ref(false)
interface WebSettings {
  enable: boolean
  trustedProxies: string[] | null
  // lanCidrs 为全局额外视为内网的访客网段（如组网的 100.64.0.0/10）
  lanCidrs?: string[] | null
  // realIPFrom 为可信代理（CDN / WAF 回源地址段），为空不启用真实 IP；realIPHeaders 为按顺序查找的真实 IP 头
  realIPFrom: string[] | null
  realIPHeaders: string[] | null
  // realPortHeader 为可信代理写入访客源端口的请求头，为空表示代理不提供端口
  realPortHeader?: string
  oauthCallbackBase: string
  oauthProviders: OAuthProvider[]
  autoBanSeconds: number
  authUsers: AuthUser[]
  ssoDomains: string[] | null
  oidc: OIDCSettings
  // selfServicePassword 为是否允许共享用户自助修改密码
  selfServicePassword: boolean
  // authMarkerKey 为认证标记密钥（双层 Gately 两端相同），已保存时为脱敏占位符
  authMarkerKey?: string
}
const settings = ref<WebSettings>()
// ssoDomainSet 表示全局设置中已配置单点登录域，站点的「后台登录免认证」依赖它；打开站点编辑时刷新（读取失败时不提示）
const ssoDomainSet = ref(true)
// 定时刷新，标签页在后台时暂停；编辑对话框打开时也暂停，避免列表重新渲染打断编辑。
// 轮询带上次的 ETag，列表没变化时服务端返回 304，跳过解析与重新渲染
const polling = usePolling(() => (listenerVisible.value || siteVisible.value || settingsVisible.value ? undefined : poll()), 5000)
// 编辑弹窗的未保存保护：Esc、遮罩、关闭按钮、路由离开、刷新与搜索跳转都会先询问；只读查看不保护
const listenerGuard = useEditGuard({ visible: listenerVisible, value: () => [editingListener.value, copyListenerSites.value], disabled: () => readonly.value })
const siteGuard = useEditGuard({ visible: siteVisible, value: () => [site.value, siteOwnerKey.value, forwardAuthOn.value], disabled: () => readonly.value })
const settingsGuard = useEditGuard({ visible: settingsVisible, value: () => settings.value, disabled: () => readonly.value })
// deleteListenerText 删除监听的确认文案带上名称与站点数
function deleteListenerText(l: ListenerView) {
  return deleteListenerMessage(listenerLabel(l), (l.sites ?? []).length)
}
let listEtag = ''
let listEtagLocale = ''

// 按逗号（含中文逗号）或空白拆分
// 分路径后端没有自己的 ID：按对象分配稳定的 key，删除前面的路径时，后面路径的输入框状态（如文本模式）不会串位
const locKeys = new WeakMap<object, number>()
let locSeq = 0
function locKey(loc: object) {
  let k = locKeys.get(loc)
  if (k === undefined) {
    k = ++locSeq
    locKeys.set(loc, k)
  }
  return k
}

const splitCsv = (v: string) =>
  v
    .split(/[\s,，]+/)
    .map((x) => x.trim())
    .filter(Boolean)
// 输入框保留原始文本，回车可正常换行（见 useListText）
const bind = (get: () => string[] | null | undefined, set: (v: string[]) => void) => useListText(get, set, { split: splitLines })
const domainsText = bind(() => site.value.domains, (v) => (site.value.domains = v))
const targetsText = bind(() => site.value.targets, (v) => (site.value.targets = v))
const usersText = bind(() => site.value.users, (v) => (site.value.users = v))
const oauthUsersText = bind(() => site.value.oauthUsers, (v) => (site.value.oauthUsers = v))
const ipText = bind(() => site.value.ipList, (v) => (site.value.ipList = v))
const ipDenyText = bind(() => site.value.ipDenyList, (v) => (site.value.ipDenyList = v))
const fwdHeadersText = useListText(() => site.value.forwardAuth?.copyHeaders, (v) => (site.value.forwardAuth.copyHeaders = v), {
  split: splitCsv,
  separator: ', ',
})
// 转发认证以地址非空表示启用，勾选框单独记录，取消勾选时保存为空地址
const forwardAuthOn = ref(false)
// 本站点是否启用了任一认证方式，启用时不能转发 Gately 登录 Cookie
const localAuthOn = computed(() => site.value.webAuth || site.value.basicAuth || forwardAuthOn.value)
// 站点是否有反向代理后端：反向代理站点，或启用认证并配置了按用户分流的其他类型站点（#79）
const hasBackends = computed(() => site.value.type === 'proxy' || (localAuthOn.value && site.value.userRoutes.length > 0))
// 有邮箱、显示名、分组可传的认证方式：使用共享用户的基本/网页认证，或转发认证
const richIdentityOn = computed(() => forwardAuthOn.value || ((site.value.webAuth || site.value.basicAuth) && site.value.sharedUsers))
const identityFields: IdentityField[] = ['user', 'email', 'name', 'groups']
const identityFieldLabels: Record<IdentityField, string> = {
  user: 'web.identityFieldUser',
  email: 'web.identityFieldEmail',
  name: 'web.identityFieldName',
  groups: 'web.identityFieldGroups',
}
// 常用请求头名与 Authelia 等认证服务一致，也用作输入框的占位提示
const identityPlaceholders: Record<IdentityField, string> = {
  user: 'Remote-User',
  email: 'Remote-Email',
  name: 'Remote-Name',
  groups: 'Remote-Groups',
}
// 当前认证方式可传、但列表中还没有的字段
const missingIdentityPresets = computed(() =>
  identityFields.filter((f) => (f === 'user' || richIdentityOn.value) && !site.value.identityHeaders.some((ih) => ih.field === f)),
)
// 新增一行，字段默认取第一个还没用到的可传字段
function addIdentityHeader() {
  site.value.identityHeaders.push({ header: '', field: missingIdentityPresets.value[0] ?? 'user' })
}
// 一次补齐常用的 Remote-* 请求头，已用到的请求头名不再添加
function addIdentityPresets() {
  const used = new Set(site.value.identityHeaders.map((ih) => headerKey(ih.header)))
  for (const f of missingIdentityPresets.value) {
    if (!used.has(headerKey(identityPlaceholders[f]))) {
      site.value.identityHeaders.push({ header: identityPlaceholders[f], field: f })
    }
  }
}
// headerKey 与后端一致：不区分大小写，- 与 _ 视为相同
function headerKey(name: string) {
  return name.trim().toLowerCase().replaceAll('_', '-')
}
const trustedText = bind(
  () => settings.value?.trustedProxies,
  (v) => {
    if (settings.value) {
      settings.value.trustedProxies = v
    }
  },
)

const lanCidrsText = bind(
  () => settings.value?.lanCidrs,
  (v) => {
    if (settings.value) {
      settings.value.lanCidrs = v
    }
  },
)

const realIPFromText = bind(
  () => settings.value?.realIPFrom,
  (v) => {
    if (settings.value) {
      settings.value.realIPFrom = v
    }
  },
)
// 常见代理写入真实地址的请求头，也可输入自定义头名；选择顺序即查找顺序
const realIPHeaderOptions = ['CF-Connecting-IP', 'X-Forwarded-For', 'X-Real-IP', 'True-Client-IP']
const realIPHeaders = computed({
  get: () => settings.value?.realIPHeaders ?? [],
  set: (v: string[]) => {
    if (settings.value) {
      settings.value.realIPHeaders = v
    }
  },
})
// 常见代理写入访客源端口的请求头（如 nginx 的 proxy_set_header X-Real-Port $remote_port），也可输入自定义头名
const realPortHeaderOptions = ['X-Real-Port', 'X-Forwarded-For-Port', 'X-Client-Port']
const realPortHeader = computed({
  get: () => settings.value?.realPortHeader ?? '',
  set: (v: string | undefined) => {
    if (settings.value) {
      settings.value.realPortHeader = (v ?? '').trim()
    }
  },
})

function emptySite(): Site {
  return {
    name: '',
    enable: true,
    group: '',
    domains: [],
    type: 'proxy',
    targets: [],
    insecureSkipVerify: false,
    useTargetHost: false,
    disableKeepAlives: false,
    sendProxyProtocol: false,
    forwardedHeaders: true,
    upstreamSniFromHost: false,
    upstreamH2c: false,
    passAuthCookies: false,
    forwardAdminCookies: false,
    locations: [],
    userRoutes: [],
    identityHeaders: [],
    redirectTo: '',
    redirectCode: 302,
    keepPath: true,
    root: '',
    listDir: false,
    cleanUrls: false,
    notFoundPage: '',
    spaFallback: false,
    panel: '',
    text: '',
    contentType: '',
    statusCode: 200,
    basicAuth: false,
    webAuth: false,
    sharedUsers: false,
    users: [],
    oauthUsers: [],
    ipMode: '',
    ipList: [],
    ipSets: [],
    ipDenyList: [],
    ipDenySets: [],
    requestHeaders: [],
    responseHeaders: [],
    cors: false,
    accessLog: false,
    waf: '',
    remark: '',
    authOptional: false,
    adminPass: false,
    trustAuthUsers: false,
    trustBackendAuth: false,
    forwardAuth: { url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] },
    countryMode: '',
    countries: [],
    denyClose: false,
    knock: '',
    knockLan: false,
    knockLanCidrs: [],
    knockGrant: emptyKnockGrant(),
    rules: [],
    shareLinks: [],
    lbPolicy: '',
    health: { enable: false, mode: 'http', path: '/', interval: 10, timeout: 3, fails: 3, passes: 2 },
    timeouts: { connect: 0, tlsHandshake: 0, responseHeader: 0 },
    clientTimeouts: { readIdle: 0, writeIdle: 0 },
    compress: false,
    rateLimit: { enable: false, rate: 10, burst: 20, maxConns: 0 },
    cache: { enable: false, ttl: 0, maxMb: 64, rules: [] },
    rewrites: [],
    errorPage: emptyErrorPage(),
    robots: '',
    robotsText: '',
    favicon: '',
    loginStyle: '',
  }
}

function emptyListener(): Listener {
  return {
    name: '',
    enable: true,
    network: 'tcp',
    listenIp: '',
    port: 443,
    tls: true,
    minTls: '1.2',
    http3: false,
    ech: { enable: false, publicName: '' },
    plainHttp: '',
    httpPort: 0,
    httpPortMode: '',
    acceptProxyProtocol: false,
    accessScheme: '',
    accessPort: 0,
    autoFirewall: false,
    sites: [],
    default: { ...emptySite(), enable: false },
    remark: '',
  }
}

// forwardSources 为协议分流与端口转发的规则，用来推算只对本机开放、经四层转发进入的监听的对外端口；
// 模块未开启或读取失败（如令牌无权限）时为空，链接按监听端口生成
const forwardSources = ref<ForwardSource[]>([])

async function loadForwards() {
  forwardSources.value = await loadForwardSources()
}

// listenerEntry 返回监听经四层转发的入口（不区分域名，按默认目标），手动填写了访问端口时不推算
function listenerEntry(l: Listener): ForwardEntry | null {
  if (l.accessPort) {
    return null
  }
  return forwardedEntry(l, '', forwardSources.value)
}

// entryText 说明自动识别出的访问端口来自哪条转发规则
function entryText(e: ForwardEntry): string {
  const module = t(`nav.items.${e.kind}.title`)
  return t('web.accessAutoVia', { port: e.port, module, rule: e.rule })
}

// editingEntry 为编辑中的监听自动识别出的入口，用作访问端口输入框的占位与说明
const editingEntry = computed(() => forwardedEntry(editingListener.value, '', forwardSources.value))

// domainLinks 返回站点各域名及其访问地址，不能拼成具体地址的域名（如 *.example.com）link 为 null。
// 未手动填写访问端口时，若有协议分流或端口转发把该域名的连接转到这个监听，用转发的入口端口生成链接
function domainLinks(l: Listener, s: Site): { domain: string; link: SiteLink | null }[] {
  return (s.domains ?? []).map((domain) => {
    const entry = l.accessPort ? null : forwardedEntry(l, domain, forwardSources.value)
    return { domain, link: siteLink(domain, entry ? { ...l, accessPort: entry.port } : l) }
  })
}

// accessPortInput 把 0（使用监听端口）映射为输入框的空值
const accessPortInput = computed<number | undefined>({
  get: () => editingListener.value.accessPort || undefined,
  set: (v) => {
    editingListener.value.accessPort = v ?? 0
  },
})

// accessExample 为表单说明里展示的示例地址，随所选协议与端口变化
const accessExample = computed(() => {
  const l = editingListener.value
  const eff = !l.accessPort && editingEntry.value ? { ...l, accessPort: editingEntry.value.port } : l
  return siteLink('example.com', eff)?.text ?? `${accessScheme(eff)}://example.com:${accessPort(eff)}`
})

// httpPortInput 把 0（不开启）映射为输入框的空值；首次填写端口时默认跳转到 HTTPS
const httpPortInput = computed<number | undefined>({
  get: () => editingListener.value.httpPort || undefined,
  set: (v) => {
    const l = editingListener.value
    l.httpPort = v ?? 0
    if (l.httpPort && !l.httpPortMode) {
      l.httpPortMode = 'redirect'
    }
  },
})

// httpPortEntryWarn：额外 HTTP 端口跳转到 HTTPS，但监听经转发入口访问且未填写访问端口时，跳转地址会用到外部不可达的监听端口
const httpPortEntryWarn = computed(() => {
  const l = editingListener.value
  return !!(l.tls && l.httpPort && l.httpPortMode === 'redirect' && !l.accessPort && editingEntry.value && editingEntry.value.port !== l.port)
})

// 打开编辑框时监听未开启 HTTPS 且已填写 HTTP 端口：后端把处理方式规范化成了直接服务，这不是用户的选择。
// 此后在对话框中开启 HTTPS 时恢复默认的跳转；用户在对话框里自己选过的处理方式不受影响
const httpModeNormalized = ref(false)
watch(
  () => editingListener.value,
  (l) => {
    httpModeNormalized.value = !l.tls && !!l.httpPort
  },
  { immediate: true },
)
watch(
  () => editingListener.value.tls,
  (tls) => {
    const l = editingListener.value
    if (tls && httpModeNormalized.value && l.httpPort && l.httpPortMode === 'serve') {
      l.httpPortMode = 'redirect'
    }
    if (tls) {
      httpModeNormalized.value = false
    }
  },
)

// httpPortText 为列表中额外 HTTP 端口的标签：开启 HTTPS 且跳转时注明跳转
function httpPortText(l: Listener) {
  const redirect = l.tls && (l.httpPortMode || 'redirect') === 'redirect'
  return redirect ? t('web.httpPortRedirectTag', { port: l.httpPort }) : t('web.httpPortServeTag', { port: l.httpPort })
}

function plainHttpText(v: string) {
  return v === 'redirect' ? t('web.plainHttpRedirectTag') : t('web.plainHttpServeTag')
}

function networkText(n: string) {
  const map: Record<string, string> = { tcp: t('web.networkDual'), tcp4: t('web.networkIpv4'), tcp6: t('web.networkIpv6') }
  return map[n] ?? n
}

// listenerNetworkText 为监听卡片上的网络标签：填了具体监听地址时只监听该地址，地址族已由地址本身决定
// （如 127.0.0.1 只有 IPv4），“双栈”之类的标签反而误导，返回空不显示
function listenerNetworkText(l: Listener): string {
  if ((l.listenIp ?? '').trim()) {
    return ''
  }
  return networkText(l.network)
}

// listenerStatus 计算监听展示状态：停用的监听只显示“已停用”
function listenerStatus(l: ListenerView): { type: StatusType; text: string; title?: string } {
  if (moduleOff.value) {
    return { type: 'off', text: t('web.moduleOff') }
  }
  if (!l.enable) {
    return { type: 'off', text: t('web.statusOff') }
  }
  if (l.error) {
    return { type: 'error', text: listenErrorText(l), title: l.error }
  }
  if (l.running) {
    return { type: 'running', text: t('common.running') }
  }
  return { type: 'warn', text: t('web.statusNotRunning') }
}

// listenErrorText 把监听失败的常见系统错误换成本地化说明（端口被占用、没有权限、本机没有该地址），其他错误显示原文
function listenErrorText(l: Pick<ListenerView, 'error' | 'port'>): string {
  const err = l.error ?? ''
  switch (listenErrorKind(err)) {
    case 'inUse':
      return t('web.errPortInUse', { port: l.port })
    case 'permission':
      return t('web.errPortPermission', { port: l.port })
    case 'addr':
      return t('web.errListenAddr')
  }
  return err
}

function typeText(ty: string) {
  const map: Record<string, string> = { proxy: t('web.typeProxy'), redirect: t('web.typeRedirect'), static: t('web.typeStatic'), panel: t('web.typePanel'), text: t('web.typeText'), close: t('web.typeClose') }
  return map[ty] ?? ty
}

function summary(s: Site) {
  switch (s.type) {
    case 'proxy':
      return (s.targets ?? []).join(' | ')
    case 'redirect':
      return `${s.redirectCode} → ${s.redirectTo}`
    case 'static':
      return s.root
    case 'panel':
      return panelOptions.value.find((p) => p.key === s.panel)?.name ?? s.panel
    case 'close':
      return '444'
    default:
      return `${s.statusCode} ${s.text.slice(0, 30)}`
  }
}

// hasDefaultRow 判断默认站点是否已配置（已配置时显示在站点列表最后）
function hasDefaultRow(l: ListenerView) {
  return siteRows(l).some((r) => r.isDefault)
}

function siteRows(l: ListenerView): SiteRow[] {
  const rows = (l.sites ?? []).map((s, i) => ({ site: s, index: i, isDefault: false }))
  if (l.default.enable || (l.default.targets ?? []).length || l.default.type !== 'proxy') {
    rows.push({ site: l.default, index: -1, isDefault: true })
  }
  return rows
}

// 列表的筛选、排序与分组 ----

// filterText 按域名、名称、分组、后端与备注筛选站点（排序模式下不筛选，避免只调整到部分站点的顺序）
const filterText = ref('')
// 排序模式、多选与拖动状态；站点 id 为 监听key/站点key，拖到其他监听即移动站点
const sel = useSortSelect()
const { sortMode, batchMode, selecting } = sel
// siteFiltering 表示正在按搜索词筛选站点，此时展开所有监听，避免匹配的站点藏在收起的卡片里
const siteFiltering = computed(() => !sortMode.value && !!filterText.value.trim())
// 分组的收起状态按 监听key/分组名 持久化，与监听器的收起状态分开存放
const groupFold = useCollapsed('web.groups')
const hasSites = computed(() => listeners.value.some((l) => siteRows(l).length > 0))
const canSort = computed(() => listeners.value.length > 1 || listeners.value.some((l) => (l.sites ?? []).length > 1))
const busy = ref(false)

function siteId(l: ListenerView, row: SiteRow) {
  return `${l.key}/${row.site.key ?? row.index}`
}

// siteSections 把普通站点按分组归类：分组按首次出现的顺序排列，未分组的站点放在最后；默认站点不参与
function siteSections(l: ListenerView): Section<SiteRow>[] {
  const rows = (l.sites ?? []).map((s, i) => ({ site: s, index: i, isDefault: false }))
  return buildSections(rows, (r) => r.site.group ?? '')
}

// siteHasAuth 判断站点是否开启了认证（移到明文 HTTP 监听时需要提醒）
function siteHasAuth(s: Site) {
  return !!(s.basicAuth || s.webAuth || s.forwardAuth?.url)
}

// moveListeners 为移动站点时可选的目标监听
const moveListeners = computed<MoveListener[]>(() =>
  listeners.value.map((l) => ({
    key: l.key,
    name: l.name,
    tls: l.tls,
    port: l.port,
    groups: [...new Set((l.sites ?? []).map((s) => s.group ?? '').filter(Boolean))],
    authSites: (l.sites ?? []).filter(siteHasAuth).map((s) => s.key ?? ''),
  })),
)

function listenerOption(l: { name: string; tls: boolean; port: number }) {
  return `${l.name || t('web.unnamedListener')} (${l.tls ? 'https' : 'http'} :${l.port})`
}

const allSiteIds = computed(() => listeners.value.flatMap((l) => flatten(siteSections(l)).map((r) => siteId(l, r))))
// 每个监听独立分页，“当前页”只选当前渲染的站点；跨页选择显式使用完整匹配集。
const scopeIds = computed(() => batchMode.value
  ? listeners.value.flatMap((l) => selectableIds(displayItems(l), (row) => !row.isDefault))
  : allSiteIds.value)
const pageIds = computed(() => listeners.value.flatMap((l) => selectableIds(visibleItems(l), (row) => !row.isDefault)))
sel.bindScope(scopeIds, [filterText])
// 已选项里不在当前显示页的数量：工具栏提示，避免误以为只选了眼前这一页
const offPageSelected = computed(() => offPageCount(sel.selected.value, pageIds.value))

// 手机头部「更多」菜单的命令分发
function onToolbarMore(cmd: string) {
  switch (cmd) {
    case 'topology':
      router.push({ name: 'webtopology' })
      break
    case 'toggleAll':
      setAll(listeners.value.map((l) => l.key), !allListenersCollapsed.value)
      break
    case 'importNginx':
      nginxImport.value?.open()
      break
    case 'settings':
      openSettings()
      break
    case 'addListener':
      openListener()
      break
    case 'routeMatch':
      routeMatch.value?.open()
      break
  }
}
const allGroupNames = computed(() => listeners.value.flatMap((l) => (l.sites ?? []).map((s) => s.group ?? '')).filter(Boolean))

function siteMatches(s: Site, q: string) {
  return [s.name, s.group ?? '', s.remark, ...(s.domains ?? []), summary(s)].join('\n').toLowerCase().includes(q)
}

function groupCollapsed(l: ListenerView, name: string) {
  return groupFold.isCollapsed(`${l.key}/${name}`)
}

function toggleGroup(l: ListenerView, name: string) {
  groupFold.setCollapsed(`${l.key}/${name}`, !groupCollapsed(l, name))
}

// displayItems 生成监听器下依次显示的分组标题与站点行；默认站点固定在最后
function displayItems(l: ListenerView): GroupItem<SiteRow>[] {
  const items = displayGroupItems(siteSections(l), (r) => siteId(l, r), {
    query: filterText.value,
    sorting: sortMode.value,
    batching: batchMode.value,
    matches: (r, q) => siteMatches(r.site, q),
    isCollapsed: (name) => groupCollapsed(l, name),
    isSelected: sel.isSelected,
    groupIdPrefix: `${l.key}/`,
  })
  const q = sortMode.value ? '' : filterText.value.trim().toLowerCase()
  const deflt = siteRows(l).find((r) => r.isDefault)
  if (!batchMode.value && deflt && (!q || siteMatches(deflt.site, q))) {
    items.push({ kind: 'item', id: `${l.key}/__default`, item: deflt, grouped: false, canUp: false, canDown: false })
  }
  return items
}

// saveSiteOrder 按新的分组与顺序重排站点并保存；站点匹配与顺序无关，只改变列表中的显示顺序
async function saveSiteOrder(lv: ListenerView, sections: Section<SiteRow>[] | null) {
  if (!sections) {
    return
  }
  const l = plain(lv)
  const sites = l.sites ?? []
  l.sites = sections.flatMap((sec) => sec.items.map((r) => ({ ...sites[r.index], group: sec.name })))
  busy.value = true
  try {
    await putListener(l)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

// moveSite 在站点所在分组内上移或下移一位
async function moveSite(l: ListenerView, id: string, d: number) {
  await saveSiteOrder(l, moveStep(siteSections(l), (r) => siteId(l, r), id, d))
  await load()
}

// moveGroup 整体移动一个分组；未分组的站点始终在最后
async function moveGroup(l: ListenerView, index: number, d: number) {
  await saveSiteOrder(l, moveSection(siteSections(l), index, d))
  await load()
}

// setGroupSelected 把选中的站点移到指定分组末尾（留空为移出分组），每个监听器各自保存
async function setGroupSelected(name: string) {
  const ids = new Set(scopeIds.value.filter(sel.isSelected))
  for (const l of listeners.value) {
    const next = moveInto(siteSections(l), (r) => siteId(l, r), ids, { group: name })
    await saveSiteOrder(l, next)
  }
  await load()
}

// ---- 批量操作：启停、删除、增删或替换域名、修改部分选项，全部由 WebBatch 一次请求提交 ----

const batchDialog = ref<InstanceType<typeof WebBatch>>()

// selectedSites 把选中的站点 id（监听key/站点key）转为接口引用，并给出站点名称用于确认提示
function selectedSites(): { refs: SiteRef[]; names: string[] } {
  const refs: SiteRef[] = []
  const names: string[] = []
  const selected = new Set(scopeIds.value.filter(sel.isSelected))
  for (const l of listeners.value) {
    for (const row of flatten(siteSections(l))) {
      const key = row.site.key
      if (key && selected.has(siteId(l, row))) {
        refs.push({ listener: l.key, site: key })
        names.push(`${listenerOption(l)} · ${row.site.name || row.site.domains?.[0] || key}`)
      }
    }
  }
  return { refs, names }
}

// 批量弹窗打开期间列表仍会轮询。确认时按站点和监听的组合键核对，允许单纯重排。
function selectionCurrent(refs: SiteRef[]) {
  const keys = new Set(scopeIds.value.filter(sel.isSelected))
  return batchMode.value && keys.size === refs.length && refs.every((r) => keys.has(`${r.listener}/${r.site}`))
}

// runBatch 串行化批量操作，期间禁用工具栏；成功后清空选择
async function runBatch(fn: (refs: SiteRef[], names: string[]) => Promise<boolean | undefined>) {
  const { refs, names } = selectedSites()
  if (!refs.length || busy.value) {
    return
  }
  busy.value = true
  try {
    if (await fn(refs, names)) {
      sel.clearSelection()
    }
  } finally {
    busy.value = false
  }
}

const batchEnable = (on: boolean) => runBatch((refs, names) => batchDialog.value!.enable(refs, on, names))
const batchRemove = () => runBatch((refs, names) => batchDialog.value!.remove(refs, names))

function openBatch(mode: 'domains' | 'options' | 'move') {
  const { refs } = selectedSites()
  if (refs.length) {
    batchDialog.value?.open(mode, refs)
  }
}

// renameGroup 重命名监听器下的一个分组：组内站点一起改名，位置与顺序不变；新名称已存在时并入该分组
const askGroupName = useGroupRename()
async function renameGroup(l: ListenerView, name: string) {
  const names = [...new Set((l.sites ?? []).map((s) => s.group ?? '').filter(Boolean))]
  const to = await askGroupName(name, names)
  if (to === null) {
    return
  }
  // 合并到已有分组时两个分组的站点按原位置合在一起：先出现的分组位置保留
  const merged = renameSection(siteSections(l), name, to)
  const wasCollapsed = groupCollapsed(l, name)
  await saveSiteOrder(l, merged)
  groupFold.setCollapsed(`${l.key}/${to}`, wasCollapsed || groupCollapsed(l, to))
  groupFold.setCollapsed(`${l.key}/${name}`, false)
  await load()
}

async function moveListener(i: number, d: number) {
  const keys = listeners.value.map((l) => l.key ?? '')
  const j = i + d
  if (j < 0 || j >= keys.length) {
    return
  }
  ;[keys[i], keys[j]] = [keys[j], keys[i]]
  try {
    await api.put('/api/webservice/listeners-order', { keys })
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
  await load()
}

// dragFrom 为正在拖动的站点所在的监听，用于在没有普通站点的其他监听中显示放置区
const dragFrom = ref('')

// onDragStart 开始拖动：拖动选中的站点时同一监听器内的全部选中站点一起移动
function onDragStart(l: ListenerView, id: string, e: DragEvent) {
  dragFrom.value = l.key
  sel.dragStart(id, allSiteIds.value.filter((x) => x.startsWith(`${l.key}/`)), e)
}

function onDragEnd() {
  dragFrom.value = ''
  sel.resetDrag()
}

// onDrop 放下站点：放到站点上方或下方即插入该位置并加入其分组，放到分组标题上即移到该分组末尾；
// 放到其他监听中时确认后移到该监听的对应位置
async function onDrop(l: ListenerView) {
  const d = sel.takeDrop()
  dragFrom.value = ''
  const prefix = `${l.key}/`
  if (!d || !d.over.id.startsWith(prefix)) {
    return
  }
  const ids = [...d.ids]
  if (ids.every((id) => id.startsWith(prefix))) {
    const sections = siteSections(l)
    const idOf = (r: SiteRow) => siteId(l, r)
    const target = dropTarget(sections, idOf, d.over, prefix)
    if (target) {
      await saveSiteOrder(l, moveInto(sections, idOf, d.ids, target))
      await load()
    }
    return
  }
  // 跨监听：拖动的站点都来自同一个其他监听（dragStart 只带上同一监听内的选中项），按显示顺序提交
  const drop = crossListenerDrop(ids, d.over, l.key, listeners.value.map((x) => x.key))
  const src = drop && listeners.value.find((x) => x.key === drop.from)
  if (!drop || !src) {
    return
  }
  const refs: SiteRef[] = []
  const names: string[] = []
  for (const row of flatten(siteSections(src))) {
    if (row.site.key && d.ids.has(siteId(src, row))) {
      refs.push({ listener: src.key, site: row.site.key })
      names.push(row.site.name || row.site.domains?.[0] || row.site.key)
    }
  }
  if (!refs.length || busy.value) {
    return
  }
  busy.value = true
  try {
    if (await batchDialog.value!.move(refs, names, drop.target)) {
      sel.clearSelection()
    }
  } finally {
    busy.value = false
  }
}

// 去掉运行状态字段，得到可提交的监听配置
function plain(l: ListenerView): Listener {
  // 剥离仅用于展示的运行态字段，后端保存接口会拒绝未知字段
  // siteCerts 为站点证书匹配结果，同样只用于展示，漏剥会让添加/编辑站点被后端以未知字段拒绝
  const { running: _r, error: _e, stats: _s, upstreams: _u, firewall: _f, firewallFailed: _ff, siteCerts: _sc, ...rest } = l
  return JSON.parse(JSON.stringify(rest))
}

async function putListener(l: Listener) {
  const { key, ...body } = l
  await api.put(`/api/webservice/listeners/${key}`, body)
}

async function load() {
  try {
    // 首次进入、保存后与手动刷新取完整列表，不带条件头；同时记下 ETag 供轮询使用
    const r = await getIfChanged<ListenerView[]>('/api/webservice/listeners', '')
    listeners.value = r.data ?? []
    listEtag = r.etag
    listEtagLocale = locale.value
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// poll 为定时刷新：界面语言没变时带上次的 ETag，304 表示没有变化
async function poll() {
  try {
    const r = await getIfChanged<ListenerView[]>('/api/webservice/listeners', listEtagLocale === locale.value ? listEtag : '')
    if (r.status !== 304 && r.data) {
      listeners.value = r.data
    }
    listEtag = r.etag
    listEtagLocale = locale.value
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  }
}

// 各监听独立分页；拖动排序需要完整列表，批量模式只勾选本页分组成员。
const sitePager = useGroupPagers({
  lists: () => listeners.value,
  items: displayItems,
  filterText,
  batchMode,
  isSelected: sel.isSelected,
})

// visibleItems 为监听卡片里实际渲染的分组标题与站点
function visibleItems(l: ListenerView): GroupItem<SiteRow>[] {
  return sortMode.value ? displayItems(l) : sitePager(l.key).rows.value
}

// ---- 从拓扑页跳转编辑站点 ----

// 拓扑页点“编辑”会带上 editListener、editSite 跳到本页，列表加载后打开对应站点的编辑框并清掉参数
async function openFromQuery() {
  // ?quick=1 / ?quick=https 打开快速建站向导（总览「开始使用」清单），?import=nginx 打开 nginx 导入（「导入现有配置」）
  const quick = route.query.quick
  const imp = route.query.import
  if (typeof quick === 'string' || imp === 'nginx') {
    await router.replace({ query: {} })
    if (typeof quick === 'string') {
      void quickSite.value?.open({ https: quick === 'https' ? true : undefined })
    } else {
      nginxImport.value?.open()
    }
    return
  }
  const lk = route.query.editListener
  const sk = route.query.editSite
  if (typeof lk !== 'string' || typeof sk !== 'string') {
    return
  }
  await router.replace({ query: {} })
  withRow(lk, sk, openSite)
}

// withRow 按监听 key 与站点 key（默认站点为 default）找到站点行，交给已有的编辑入口
function withRow(lk: string, sk: string, fn: (l: ListenerView, row: SiteRow) => void) {
  const l = listeners.value.find((x) => x.key === lk)
  if (!l) {
    return
  }
  const row = siteRows(l).find((r) => statKey(r) === sk)
  if (row) {
    fn(l, row)
  }
}

// openListener 打开监听编辑框：copy 为 true 时以 l 为模板新建副本，可选带上其中的站点
// listenerAdv 为监听表单是否展开「高级设置」
const listenerAdv = ref(false)
// listenerAdvCount 为高级设置中与默认值不同的字段数，收起时提示
const listenerAdvCount = computed(() => {
  const l = editingListener.value
  return [
    l.network && l.network !== 'tcp',
    !!l.httpPort,
    !!(l.accessScheme || l.accessPort),
    l.tls && l.minTls && l.minTls !== '1.2',
    l.tls && !!l.plainHttp,
    l.tls && l.http3,
    l.tls && !!l.ech?.enable,
    l.acceptProxyProtocol,
    l.autoFirewall,
    !!l.remark?.trim(),
  ].filter(Boolean).length
})

// echSavedName 为打开编辑框时已保存的 ECH 公开域名，改动后展示的配置不再有效，需保存后重新生成
const echSavedName = ref('')
// echConfigShown 为是否展示 ECHConfigList：只在编辑已保存、公开域名未改动的监听时有效
const echConfigShown = computed(() => {
  const l = editingListener.value
  return !!(l.key && l.ech?.enable && l.ech.configList && l.ech.publicName.trim().toLowerCase() === echSavedName.value)
})
// echRecordExample 为可直接参考的 HTTPS 记录写法
const echRecordExample = computed(() => {
  const l = editingListener.value
  const host = l.sites?.flatMap((s) => s.domains ?? []).find((d) => d && !d.includes('*')) || 'example.com'
  return echHttpsRecord(host, l.ech?.configList ?? '', l)
})

async function rotateEch() {
  const l = editingListener.value
  if (!l.key) {
    return
  }
  try {
    await ElMessageBox.confirm(t('web.echRotateConfirm'), t('web.echRotate'), { type: 'warning' })
  } catch {
    return
  }
  try {
    const saved = await api.post<ListenerView>(`/api/webservice/listeners/${l.key}/ech/rotate`, {})
    if (l.ech && saved.ech) {
      l.ech.configList = saved.ech.configList
      l.ech.keys = saved.ech.keys
    }
    ElMessage.success(t('web.echRotated'))
    emit('saved')
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function openListener(l?: ListenerView, copy = false) {
  editingListener.value = l ? plain(l) : emptyListener()
  if (!editingListener.value.ech) {
    editingListener.value.ech = { enable: false, publicName: '' }
  }
  echSavedName.value = (l?.ech?.publicName ?? '').trim().toLowerCase()
  listenerAdv.value = listenerAdvCount.value > 0
  copyListenerFrom.value = null
  copySiteCount.value = 0
  copyListenerSites.value = true
  if (l && copy) {
    copyListenerFrom.value = { key: l.key ?? '', name: listenerLabel(l) }
    copySiteCount.value = l.sites?.length ?? 0
    editingListener.value.key = ''
    editingListener.value.name = uniqueName(l.name, listeners.value.map((x) => x.name))
  }
  listenerVisible.value = true
  void nextTick(() => listenerForm.value?.clearValidate())
}

// hostPort 返回“监听地址:端口”，IPv6 地址加方括号，未指定地址显示 *
function hostPort(l: Listener) {
  const host = l.listenIp ? (l.listenIp.includes(':') ? `[${l.listenIp}]` : l.listenIp) : '*'
  return `${host}:${l.port}`
}

// listenerLabel 返回监听的显示名称：名称为空时显示监听地址
function listenerLabel(l: Listener) {
  return l.name || hostPort(l)
}

// stripShareLinks 去掉站点的分享链接：令牌可绕过认证，复制站点或监听时不带走
function stripShareLinks(s: Site): Site {
  return { ...s, shareLinks: [] }
}

async function saveListener() {
  if (!(await validateForm(listenerForm.value))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = editingListener.value
    // 密钥与配置列表由服务端维护，只提交开关与公开域名；关闭 HTTPS 时 ECH 一并关闭（此时界面隐藏了 ECH 区域）
    body.ech = { enable: !!body.tls && !!body.ech?.enable, publicName: (body.ech?.publicName ?? '').trim() }
    const from = copyListenerFrom.value
    let saved: ListenerView
    if (key) {
      saved = await api.put<ListenerView>(`/api/webservice/listeners/${key}`, body)
    } else if (from) {
      // 副本的站点不带分享链接；不复制站点时只保留监听本身与默认站点
      body.sites = copyListenerSites.value ? (body.sites ?? []).map(stripShareLinks) : []
      if (body.default) {
        body.default = stripShareLinks(body.default)
      }
      saved = await createItem<ListenerView>('/api/webservice/listeners', body, from)
    } else {
      saved = await api.post<ListenerView>('/api/webservice/listeners', body)
    }
    listenerVisible.value = false
    // 配置已保存但监听没能启动（端口被占用、没有权限等）：用警告提示原因，不能只说“已保存”
    if (saved?.enable && saved.error) {
      ElMessage({ type: 'warning', message: t('web.savedNotRunning', { reason: listenErrorText(saved) }), duration: 8000, showClose: true })
    } else {
      ElMessage.success(t('common.saved'))
    }
    emit('saved')
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggleListener(l: ListenerView, enable: boolean) {
  // 停用会让该监听下的全部站点无法访问：有引用时列出影响，有启用中的站点时即使没有引用也要确认
  const enabledSites = (l.sites ?? []).filter((s) => s.enable).length
  if (!enable && !(await confirmImpact({ kind: 'listener', key: l.key, name: l.name, action: 'disable', always: enabledSites > 0, message: enabledSites > 0 ? t('viewState.disableListenerConfirm', { name: listenerLabel(l), count: enabledSites }) : undefined }))) {
    return
  }
  try {
    await api.put(`/api/webservice/listeners/${l.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeListener(l: ListenerView) {
  if (!(await confirmImpact({ kind: 'listener', key: l.key, name: l.name, action: 'delete', message: deleteListenerText(l) }))) {
    return
  }
  try {
    await api.del(`/api/webservice/listeners/${l.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

const statsDialog = ref<InstanceType<typeof SiteStats>>()

// statKey 返回站点在监听统计中的键：默认站点固定为 default
function statKey(row: SiteRow) {
  return row.isDefault ? 'default' : (row.site.key ?? '')
}

// siteStat 返回站点的请求统计，监听未运行或站点未生效时为 undefined
// certState 返回 HTTPS 站点的证书状态；HTTP 监听、默认站点与没有可检查域名的站点为 null（不显示）
function certState(l: ListenerView, row: SiteRow): SiteCertState | null {
  if (!l.tls || row.isDefault || !row.site.key) {
    return null
  }
  return siteCertState(l.siteCerts?.[row.site.key], Date.now())
}

// certText 为站点行上的证书说明
function certText(st: SiteCertState): string {
  switch (st.kind) {
    case 'missing':
      return t('web.certMissing', { domains: st.missing.join(', ') })
    case 'expired':
      return t('web.certExpired')
    case 'expiring':
      return t('web.certExpiring', { days: Math.max(0, st.days ?? 0) })
  }
  return st.days === null ? t('web.certOkNoDate') : t('web.certOk', { days: st.days })
}

// certTitle 为悬停提示：逐个域名列出匹配到的证书
function certTitle(l: ListenerView, row: SiteRow): string {
  return (l.siteCerts?.[row.site.key ?? ''] ?? []).map((c) => `${c.domain} → ${c.name || t('web.certNone')}`).join('\n')
}

// requestCert 缺证书时带上缺少的域名打开证书页的新增表单；过期或临近到期时打开证书页查看
function requestCert(st: SiteCertState) {
  if (st.kind === 'missing') {
    router.push({ name: 'ssl', query: { add: certRequestDomains(st).join(',') } })
  } else {
    router.push({ name: 'ssl', query: st.names.length ? { q: st.names[0] } : {} })
  }
}

function siteStat(l: ListenerView, row: SiteRow) {
  const k = statKey(row)
  return k ? l.stats?.[k] : undefined
}

function siteTitle(row: SiteRow) {
  return row.site.name || row.site.domains?.[0] || t('web.defaultSite')
}

function openStats(l: ListenerView, row: SiteRow) {
  statsDialog.value?.open(l.key ?? '', statKey(row), siteTitle(row))
}

// openDiagnose 打开站点体检；forwardSources 供入口检查识别只监听回环时的转发入口
const diagDialog = ref<InstanceType<typeof SiteDiagnose>>()
function openDiagnose(l: ListenerView, row: SiteRow) {
  void diagDialog.value?.open({ key: l.key ?? '', listenIp: l.listenIp, port: l.port, tls: l.tls }, statKey(row), siteTitle(row), forwardSources.value)
}
const connsDialog = ref<InstanceType<typeof SiteConns>>()
function openConns(l: ListenerView, row: SiteRow) {
  connsDialog.value?.open(l.key ?? '', statKey(row), siteTitle(row))
}

// openLogs 查看站点的访问日志：按站点名称完整匹配，没有名称时按第一个域名过滤；
// 同时限定在站点所在的监听器，同名站点分在多个监听器（如分开监听 IPv4、IPv6）时不会混入其他监听器的访客
const logsDialog = ref<InstanceType<typeof SiteLogDialog>>()
function openLogs(l: ListenerView, row: SiteRow) {
  logsDialog.value?.open({
    name: row.site.name,
    label: siteTitle(row),
    domain: row.site.domains?.[0],
    accessLog: row.site.accessLog,
    listener: l.key,
    listenerLabel: [l.name || t('web.unnamedListener'), hostPort(l), listenerNetworkText(l)].filter(Boolean).join(' · '),
  })
}

// downCount 统计站点中不可用的后端数量
function downCount(l: ListenerView, row: SiteRow) {
  const k = row.isDefault ? 'default' : (row.site.key ?? '')
  return (l.upstreams?.[k] ?? []).filter((u) => !u.healthy).length
}

// openSite 打开站点编辑框：copy 为 true 时以 row 为模板新建站点（默认站点不能复制）
function openSite(l: ListenerView, row?: SiteRow, copy = false) {
  loadIPLists()
  loadPanels()
  siteOwner = l
  siteOwnerKey.value = l.key ?? ''
  siteFromKey.value = l.key ?? ''
  siteTls.value = l.tls
  sitePort.value = l.port
  siteIndex.value = row ? row.index : -1
  siteIsDefault.value = !!row?.isDefault
  copySiteFrom.value = null
  copySiteSource = null
  // 旧配置中新增字段为 null，合并默认值后保证数组可直接编辑
  const draft: Site = row ? JSON.parse(JSON.stringify(row.site)) : emptySite()
  draft.rules = (draft.rules ?? []).map((r) => ({ ...r, ipSets: r.ipSets ?? [] }))
  draft.shareLinks = draft.shareLinks ?? []
  draft.ipSets = draft.ipSets ?? []
  draft.ipDenyList = draft.ipDenyList ?? []
  draft.ipDenySets = draft.ipDenySets ?? []
  draft.countries = draft.countries ?? []
  draft.rewrites = draft.rewrites ?? []
  draft.locations = draft.locations ?? []
  draft.userRoutes = draft.userRoutes ?? []
  draft.identityHeaders = draft.identityHeaders ?? []
  // 旧版“传递用户名”并入身份请求头列表，与后端保存时的处理一致
  if (draft.userHeader && !draft.identityHeaders.some((ih) => headerKey(ih.header) === headerKey(draft.userHeader ?? ''))) {
    draft.identityHeaders.unshift({ header: draft.userHeader, field: 'user' })
  }
  delete draft.userHeader
  draft.forwardAuth = Object.assign({ url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] }, draft.forwardAuth)
  forwardAuthOn.value = !!draft.forwardAuth.url
  // 旧配置没有这些对象，补全默认值后可直接编辑
  const defaults = emptySite()
  draft.health = { ...defaults.health, ...(draft.health ?? {}) }
  draft.timeouts = { ...defaults.timeouts, ...(draft.timeouts ?? {}) }
  draft.clientTimeouts = { ...defaults.clientTimeouts, ...(draft.clientTimeouts ?? {}) }
  draft.rateLimit = { ...defaults.rateLimit, ...(draft.rateLimit ?? {}) }
  draft.cache = { ...defaults.cache, ...(draft.cache ?? {}) }
  draft.cache.rules = (draft.cache.rules ?? []).map((r) => ({ ...r }))
  draft.errorPage = normalizeErrorPage(draft.errorPage)
  draft.robots = draft.robots ?? ''
  draft.robotsText = draft.robotsText ?? ''
  draft.favicon = draft.favicon ?? ''
  draft.loginStyle = draft.loginStyle ?? ''
  draft.knock = draft.knock ?? ''
  draft.knockLan = !!draft.knockLan
  draft.knockLanCidrs = [...(draft.knockLanCidrs ?? [])]
  draft.knockGrant = { ...emptyKnockGrant(), ...(draft.knockGrant ?? {}) }
  // 未开启放行入口时后端返回的时长与前缀为 0，开启时按默认值填写
  draft.knockGrant.minutes = draft.knockGrant.minutes || 360
  draft.knockGrant.v6Prefix = draft.knockGrant.v6Prefix || 64
  if (row && copy && !row.isDefault) {
    copySiteFrom.value = { key: row.site.key ?? '', name: siteTitle(row) }
    copySiteSource = { listener: l.key ?? '', index: row.index }
    siteIndex.value = -1
    delete draft.key
    draft.shareLinks = []
    if (draft.name) {
      draft.name = uniqueName(draft.name, (l.sites ?? []).map((s) => s.name))
    }
  }
  site.value = draft
  siteTab.value = 'basic'
  siteVisible.value = true
  // 上次打开时的校验标红不带到这次
  void nextTick(() => siteForm.value?.clearValidate())
  fetchSettings()
    .then((s) => {
      ssoDomainSet.value = !!s.ssoDomains?.length
    })
    .catch(() => {
      ssoDomainSet.value = true
    })
}

// 切换站点类型后当前页签可能不再显示（如改成断开连接），回到基本设置
watch(
  () => site.value.type,
  (type) => {
    if (type === 'close' && siteTab.value !== 'basic') {
      siteTab.value = 'basic'
    }
  },
)

// onSiteOwnerChange 切换所属监听：分享链接地址与访问控制提示按所选监听的协议与端口显示；
// 新建与复制时站点直接建在所选监听下，编辑已有站点时 siteOwner 仍为当前所在监听，保存时再移动
function onSiteOwnerChange(key: string) {
  const l = listeners.value.find((x) => x.key === key)
  if (l) {
    if (siteIndex.value < 0) {
      siteOwner = l
    }
    siteTls.value = l.tls
    sitePort.value = l.port
  }
}

// openDefaultSite 打开未配置的默认站点：用户主动配置兜底规则，编辑框里默认打开启用开关
function openDefaultSite(l: ListenerView) {
  openSite(l, { site: l.default, index: -1, isDefault: true })
  site.value.enable = true
}

// siteMovePlainRisk 判断编辑中的站点开启了认证、且要从 HTTPS 监听移到明文 HTTP 监听
const siteMovePlainRisk = computed(() => {
  if (siteIndex.value < 0 || siteOwnerKey.value === siteFromKey.value) {
    return false
  }
  const from = listeners.value.find((x) => x.key === siteFromKey.value)
  const to = listeners.value.find((x) => x.key === siteOwnerKey.value)
  return !!from && !!to && from.tls && !to.tls && siteHasAuth(site.value)
})

async function saveSite() {
  if (!siteOwner) {
    return
  }
  // 必填项先在前端检查：出错的字段都在「基本」页，切过去再标红并聚焦
  if (!(await validateForm(siteForm.value, () => void (siteTab.value = 'basic')))) {
    return
  }
  // 编辑已有站点并换了所属监听：先保存修改，再移到所选监听（新建与复制时 siteOwner 已随选择切换）
  const moveTo = !siteIsDefault.value && siteIndex.value >= 0 && siteOwnerKey.value !== siteFromKey.value ? siteOwnerKey.value : ''
  if (moveTo) {
    const target = listeners.value.find((x) => x.key === moveTo)
    let msg = t('web.siteMoveConfirm', { target: target ? listenerOption(target) : moveTo })
    if (siteMovePlainRisk.value) {
      msg += '\n\n' + t('webBatch.movePlainWarnOne')
    }
    try {
      await ElMessageBox.confirm(msg, t('webBatch.moveTitle'), {
        type: 'warning',
        confirmButtonText: t('webBatch.moveOk'),
        cancelButtonText: t('common.cancel'),
        customStyle: { whiteSpace: 'pre-line' },
      })
    } catch {
      return
    }
  }
  if (!forwardAuthOn.value) {
    site.value.forwardAuth = { url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] }
  }
  // 关闭认证或改为断开连接后，按用户分流不再显示，也不再生效，一并清空，避免保存时被隐藏的设置拦住；
  // 非反向代理站点没有分流规则时身份信息无处可传，同样清空
  if (site.value.type === 'close' || !localAuthOn.value) {
    site.value.userRoutes = []
  }
  // 后台登录免认证与信任已认证用户一样只对基本认证与网页认证生效（后端保存时同样会关闭）
  if (!site.value.webAuth && !site.value.basicAuth) {
    site.value.adminPass = false
  }
  // 信任已认证用户只对基本认证与网页认证生效，关闭这两种认证后一并关闭（后端保存时同样会关闭）
  if (!site.value.webAuth && !site.value.basicAuth) {
    site.value.trustAuthUsers = false
  }
  // 信任后端认证标记只用于不自己认证的反向代理站点（后端保存时同样会关闭）
  if (site.value.type !== 'proxy' || localAuthOn.value) {
    site.value.trustBackendAuth = false
  }
  if (!hasBackends.value) {
    site.value.identityHeaders = []
  }
  // 未填写请求头名的行视为不传；当前认证方式没有邮箱等信息时，这些行已不可选，一并去掉
  site.value.identityHeaders = site.value.identityHeaders.filter((ih) => ih.header.trim() !== '' && (ih.field === 'user' || richIdentityOn.value))
  const l = plain(siteOwner)
  l.sites = l.sites ?? []
  if (siteIsDefault.value) {
    l.default = site.value
  } else if (siteIndex.value >= 0) {
    l.sites[siteIndex.value] = site.value
  } else if (copySiteSource && copySiteSource.listener === l.key && copySiteSource.index < l.sites.length) {
    // 复制到同一监听时副本紧跟在模板之后，便于对照修改
    l.sites.splice(copySiteSource.index + 1, 0, site.value)
  } else {
    l.sites.push(site.value)
  }
  saving.value = true
  try {
    await putListener(l)
  } catch (e) {
    ElMessage.error((e as Error).message)
    saving.value = false
    return
  }
  // 先保存站点内容，再整体移到目标监听（保留站点分组，放在末尾）；移动失败时修改已保存，编辑框保持打开以便调整后重试
  if (moveTo) {
    try {
      await api.post('/api/webservice/sites/batch', { sites: [{ listener: l.key, site: site.value.key }], action: 'move', move: { listener: moveTo } })
    } catch (e) {
      ElMessage.error(t('web.siteMoveFailed', { error: (e as Error).message }))
      // 修改已保存，通知外层（如网络拓扑页）刷新
      emit('saved')
      await load()
      siteOwner = listeners.value.find((x) => x.key === l.key) ?? siteOwner
      saving.value = false
      // 内容已保存，只是没能移动：之后关闭不再提示未保存
      siteGuard.rebase()
      return
    }
  }
  siteVisible.value = false
  ElMessage.success(moveTo ? t('web.siteMoved') : t('web.savedReloaded'))
  saving.value = false
  emit('saved')
  await load()
}

async function toggleSite(lv: ListenerView, row: SiteRow, enable: boolean) {
  // 停用前列出引用该站点的性能监控告警规则；没有引用时直接停用（与原来一致）
  if (!enable) {
    const name = row.site.name || row.site.domains?.[0] || row.site.key || ''
    const key = row.isDefault ? lv.default.key : row.site.key
    if (!(await confirmImpact({ kind: 'site', key: `${lv.key}/${key ?? ''}`, name, action: 'disable' }))) {
      return
    }
  }
  const l = plain(lv)
  if (row.isDefault) {
    l.default.enable = enable
  } else if (l.sites) {
    l.sites[row.index].enable = enable
  }
  try {
    await putListener(l)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeSite(lv: ListenerView, row: SiteRow) {
  // 先列出引用该站点的对象（性能监控告警规则），没有引用时等同原来的删除确认
  const name = row.site.name || row.site.domains?.[0] || row.site.key || ''
  if (!(await confirmImpact({ kind: 'site', key: `${lv.key}/${row.site.key ?? ""}`, name, action: 'delete', message: t('web.deleteSiteConfirm') }))) {
    return
  }
  const l = plain(lv)
  l.sites?.splice(row.index, 1)
  try {
    await putListener(l)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// resetDefaultSite 清空默认站点配置并保持停用（默认站点无法删除）
async function resetDefaultSite(lv: ListenerView) {
  const l = plain(lv)
  l.default = { ...emptySite(), key: lv.default.key, enable: false }
  try {
    await putListener(l)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function fetchSettings() {
  const s = await api.get<
    Omit<WebSettings, 'oauthProviders' | 'authUsers' | 'oidc'> & { oauthProviders: OAuthProvider[] | null; authUsers: AuthUser[] | null; oidc?: Partial<OIDCSettings> | null }
  >('/api/webservice/settings')
  moduleEnabled.value = s.enable
  return { ...s, oauthProviders: s.oauthProviders ?? [], authUsers: fromAPI(s.authUsers), ssoDomains: s.ssoDomains ?? [], oidc: oidcFromAPI(s.oidc), selfServicePassword: !!s.selfServicePassword }
}

// settingsBody 生成全局设置的请求体：共享用户、单点登录域、自助改密与 OIDC 由认证用户页维护，
// 这里不提交，后端对省略的字段保留原值，避免对话框里的旧数据覆盖认证用户页刚保存的修改
function settingsBody(s: WebSettings) {
  const { authUsers: _u, ssoDomains: _d, selfServicePassword: _p, oidc: _o, ...rest } = s
  return rest
}

// generateMarkerKey 在浏览器中生成 32 个字符的随机认证标记密钥，保存后生效；另一端填写同一个值
function generateMarkerKey() {
  if (!settings.value) {
    return
  }
  const b = new Uint8Array(24)
  crypto.getRandomValues(b)
  settings.value.authMarkerKey = btoa(String.fromCharCode(...b)).replace(/\+/g, '-').replace(/\//g, '_')
}

// copyMarkerKey 复制认证标记密钥，已保存的密钥先取回明文
async function copyMarkerKey() {
  let v = settings.value?.authMarkerKey
  try {
    if (v === SECRET_MASK) {
      v = await fetchSecret('/api/webservice/settings/secrets/marker', 'authMarkerKey')
    }
    if (v) {
      copyText(v)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function openSettings() {
  settings.value = await fetchSettings()
  settingsVisible.value = true
}

// enableModule 在横幅中一键启用模块
async function enableModule() {
  enabling.value = true
  try {
    const s = await fetchSettings()
    await api.put('/api/webservice/settings', { ...settingsBody(s), enable: true })
    ElMessage.success(t('web.moduleEnabled'))
    await Promise.all([fetchSettings(), load()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    enabling.value = false
  }
}

async function saveSettings() {
  try {
    const s = settings.value
    if (!s) {
      return
    }
    await api.put('/api/webservice/settings', settingsBody(s))
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
    await Promise.all([fetchSettings(), load()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// loadIPLists 读取订阅 IP 列表；读取失败时只是不显示可选项
async function loadIPLists() {
  try {
    ipLists.value = await api.get('/api/webservice/iplists')
  } catch {
    ipLists.value = []
  }
}

// ---- 供网络拓扑页原地编辑 ----

// prepared 记录弹窗所需的数据（全局设置、WAF 实例）是否已加载；dialogOnly 模式下首次打开时才加载
let prepared: Promise<void> | undefined
function prepare() {
  if (!prepared) {
    prepared = (async () => {
      fetchSettings()
      wafInstances.value = wafAvailable.value ? await api.get('/api/waf/instances') : []
    })()
    // 加载失败时允许下次重试
    prepared.catch(() => (prepared = undefined))
  }
  return prepared
}

// editSite 打开指定站点（默认站点的 key 为 default）的编辑框；每次都重新读取监听，保证基于最新配置修改
async function editSite(lk: string, sk: string): Promise<boolean> {
  try {
    await prepare()
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
    return false
  }
  let found = false
  withRow(lk, sk, (l, row) => {
    found = true
    openSite(l, row)
  })
  if (!found) {
    ElMessage.warning(t('web.siteGone'))
  }
  return found
}

// editListenerByKey 打开指定监听的编辑框
async function editListenerByKey(lk: string): Promise<boolean> {
  try {
    await prepare()
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
    return false
  }
  const l = listeners.value.find((x) => x.key === lk)
  if (!l) {
    ElMessage.warning(t('web.siteGone'))
    return false
  }
  openListener(l)
  return true
}

defineExpose({ editSite, editListener: editListenerByKey })

onMounted(async () => {
  if (props.dialogOnly) {
    return
  }
  // 全局设置读取失败不阻止监听列表加载；列表本身失败时显示错误
  await prepare().catch(() => undefined)
  loadIPLists()
  loadForwards()
  loadPanels()
  await load()
  openFromQuery()
  polling.start()
})
</script>

<style scoped>
.empty-hint {
  margin-bottom: var(--g-space-5);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
}
/* 认证标记密钥：输入框占满剩余宽度，窄屏时按钮换到下一行 */
.marker-key {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  width: 100%;
}
.marker-key > .el-input {
  flex: 1 1 280px;
  min-width: 0;
}
.marker-key > .el-button {
  margin-left: 0;
}
.users-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.login-look-link {
  margin-left: var(--g-space-5);
}
.users-link {
  color: var(--g-text-primary);
  text-decoration: none;
}
.users-link:hover {
  text-decoration: underline;
}
.listener-hint {
  margin-bottom: var(--g-space-6);
}
.locations {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
  width: 100%;
}
.location {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
  padding: var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
}
.location-row {
  display: flex;
  gap: var(--g-space-2);
  align-items: flex-start;
}
.location-prefix {
  width: 120px;
  flex: none;
}
.location-h2c {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.location-h2c-label {
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
}
.location-h2c-select {
  width: 180px;
}
.user-route-users {
  width: 200px;
  flex: none;
}
.location-targets {
  flex: 1;
  min-width: 0;
}
.identity-field {
  width: 140px;
  flex: none;
}
.identity-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.identity-actions .el-button + .el-button {
  margin-left: 0;
}
.fw-status {
  margin-bottom: var(--g-space-3);
  overflow-wrap: anywhere;
}
.fw-status.is-failed {
  color: var(--el-color-warning);
}
.sites {
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  overflow: hidden;
}
.site {
  display: grid;
  /* 域名与后端列占主要宽度；统计列按内容宽度（最多 160px），操作列按按钮宽度 */
  grid-template-columns: 40px minmax(0, 2fr) minmax(0, 1.7fr) minmax(0, 1.2fr) fit-content(160px) auto;
  gap: var(--g-space-3) 14px;
  align-items: center;
  padding: 9px var(--g-space-3) 9px var(--g-space-5);
  font-size: var(--g-fs-md);
}
.site + .site,
.group-header + .site,
.site + .group-header {
  border-top: 1px solid var(--g-border);
}
.site-filter {
  width: 220px;
}
.text-active {
  color: var(--g-text-primary);
}
.grip {
  color: var(--el-text-color-secondary);
  cursor: grab;
}
.sites.is-sorting .site[draggable='true'] {
  cursor: grab;
}
.site.dragging {
  opacity: 0.4;
}
/* 拖动时的插入位置：上方或下方显示一条主题色线 */
.site.drop-before {
  box-shadow: inset 0 2px 0 var(--el-color-primary);
}
.form-help.warn {
  color: var(--el-color-warning);
}
.drop-zone {
  margin: var(--g-space-2) 0;
  padding: var(--g-space-5);
  border: 1px dashed var(--el-border-color);
  border-radius: var(--g-radius-sm);
  text-align: center;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-md);
}
.drop-zone.is-over {
  border-color: var(--el-color-primary);
  color: var(--g-text-primary);
  background: var(--el-color-primary-light-9);
}
.site.drop-after {
  box-shadow: inset 0 -2px 0 var(--el-color-primary);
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
.site-domains {
  /* 只在一行放不下时才断开长域名，不在任意字符处拆行 */
  overflow-wrap: anywhere;
}
.site-cert {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-0) var(--g-space-2);
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.site-cert-icon {
  flex-shrink: 0;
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
/* 删除与其他操作隔开一点，避免误点 */
.site-actions .site-del {
  margin-left: var(--g-space-2);
}
.site-pager {
  padding: var(--g-space-3) var(--g-space-5);
  border-top: 1px solid var(--g-border);
}
.empty-sites {
  padding: var(--g-space-4) var(--g-space-5);
}
.inline {
  margin-left: var(--g-space-6);
}
.w-120 {
  width: 120px;
}
.w-full {
  width: 100%;
}
.opt-warn {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.w-260 {
  width: 260px;
}
.panel-manage {
  margin-left: var(--g-space-5);
  font-size: var(--g-fs-md);
  color: var(--g-text-primary);
}
.w-160 {
  width: 160px;
}
.w-320 {
  width: 320px;
  max-width: 100%;
}
.ech-config {
  width: 100%;
  font-family: var(--el-font-family-mono, monospace);
  font-size: var(--g-fs-sm);
}
.ech-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-top: var(--g-space-3);
}
.access-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.el-checkbox {
  white-space: normal;
  height: auto;
  min-height: 32px;
}
/* 紧凑视图：站点行压成单行，域名与说明同行，超长内容省略（仅桌面宽度） */
@media (min-width: 768px) {
  .sites.is-compact .site {
    gap: var(--g-space-1) var(--g-space-5);
    padding: 3px var(--g-space-3) 3px var(--g-space-5);
    font-size: var(--g-fs-sm);
  }
  .sites.is-compact .site-main {
    display: flex;
    align-items: center;
    gap: var(--g-space-3);
  }
  .sites.is-compact .site-domains,
  .sites.is-compact .site-main .meta,
  .sites.is-compact .site-target {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    word-break: normal;
  }
  /* 域名优先完整显示，名称说明只占剩余空间 */
  .sites.is-compact .site {
    grid-template-columns: 40px minmax(0, 2.2fr) minmax(0, 1.6fr) minmax(0, 1fr) fit-content(160px) auto;
  }
  .sites.is-compact .site-main .site-domains {
    flex: 0 1 auto;
  }
  .sites.is-compact .domain-list {
    flex-wrap: nowrap;
  }
  .sites.is-compact .site-main .meta {
    flex: 1 1 0;
  }
  .sites.is-compact .site-opts {
    flex-wrap: nowrap;
    overflow: hidden;
  }
  .sites.is-compact .site-opts :deep(.el-tag) {
    flex-shrink: 0;
  }
}
/* 1680px 以下（含常见的 1440 桌面）：操作按钮只显示图标（悬停有标题），给域名与后端列留出空间；
   带文字的按钮在中文下约 360px、英文下更宽，会把域名挤成一行几个字符 */
@media (min-width: 768px) and (max-width: 1679.98px) {
  .site-actions :deep(.el-button:not(.keep-label) > span:not(.el-icon)) {
    display: none;
  }
}
@media (min-width: 768px) and (max-width: 1439.98px) {
  .site,
  .sites.is-compact .site {
    grid-template-columns: 40px minmax(0, 1.8fr) minmax(0, 1.6fr) minmax(0, 1.2fr) fit-content(130px) auto;
  }
}
/* 更窄时改为上下排列：第一行开关、域名与操作按钮，目标、选项与统计放在下面 */
@media (min-width: 768px) and (max-width: 1199.98px) {
  .site,
  .sites.is-compact .site {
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
@media (max-width: 767.98px) {
  .site-filter {
    width: 160px;
  }
  .user-route-users {
    width: 120px;
  }
  /* 手机上给字段留够宽度，德语、俄语等较长的字段名不被截断；请求头名输入框仍有约 140px */
  .identity-field {
    width: 140px;
  }
  .site {
    grid-template-columns: auto minmax(0, 1fr) auto;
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
  /* 手机上操作按钮单独占最后一行，域名列使用整行宽度 */
  .site {
    grid-template-columns: auto minmax(0, 1fr);
  }
  .site-actions {
    grid-row: auto;
    grid-column: 1 / 3;
    justify-content: flex-end;
  }
  /* 窄屏下操作按钮只显示图标（悬停有标题），避免挤压域名列 */
  .site-actions :deep(.el-button:not(.keep-label) > span:not(.el-icon)) {
    display: none;
  }
  .site-target,
  .site-opts,
  .site-stats {
    grid-column: 2 / 3;
  }
  .site-opts:empty {
    display: none;
  }
  .w-260 {
    width: 100%;
  }
  .inline {
    margin-left: 0;
  }
}
</style>
